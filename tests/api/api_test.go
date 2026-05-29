package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/models"
	routers "github.com/nabin13862715183/cloudsx/routes"
)

// ──────────────────────────────────────────────
// Test harness: shared state for all API tests
// ──────────────────────────────────────────────

var (
	testDB     *gorm.DB
	testRouter *gin.Engine
	testServer *httptest.Server

	// Credentials for the admin user created in TestMain
	adminUsername = "testadmin"
	adminPassword = "admin123456"
	adminToken    string
)

func TestMain(m *testing.M) {
	// Suppress Gin debug output
	gin.SetMode(gin.TestMode)

	// 1. Initialise config with deterministic test values.
	//    Create a temp directory and write config.json so config.LoadConfig() works.
	configDir, err := os.MkdirTemp("", "cloudsx-test-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create temp dir: %v\n", err)
		os.Exit(1)
	}
	if err := os.Chdir(configDir); err != nil {
		fmt.Fprintf(os.Stderr, "failed to chdir: %v\n", err)
		os.Exit(1)
	}

	configJSON := `{
		"port": "0",
		"database": ":memory:",
		"jwt_secret": "test-jwt-secret-key-32bytes!!",
		"log_level": "debug",
		"salt": "test-salt-value",
		"encryption_key": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4",
		"data": "",
		"web": "",
		"update_url": "",
		"log_retention": 90
	}`
	if err := os.WriteFile("config.json", []byte(configJSON), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write test config.json: %v\n", err)
		os.Exit(1)
	}

	if err := config.LoadConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to load test config: %v\n", err)
		os.Exit(1)
	}

	// 2. Open in-memory SQLite database
	testDB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open test database: %v\n", err)
		os.Exit(1)
	}

	// 3. Run GORM migrations
	if err := models.Migrate(testDB); err != nil {
		fmt.Fprintf(os.Stderr, "failed to run migrations: %v\n", err)
		os.Exit(1)
	}

	// 4. Start token blacklist cleanup
	models.StartBlacklistCleanup()

	// 5. Create test admin user directly via model
	var user models.User
	if _, err := user.CreateOrUpdateUser(testDB, 0, adminUsername, adminPassword); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create test admin user: %v\n", err)
		os.Exit(1)
	}

	// 6. Create Gin engine and register all routes
	testRouter = gin.New()
	monitorModel := models.NewMonitorModel()
	routers.InitRoutes(testRouter, testDB, monitorModel)

	// 7. Create httptest server
	testServer = httptest.NewServer(testRouter)
	defer testServer.Close()

	// 8. Obtain admin token directly via model (bypasses rate limiter on /api/user/account)
	loginResp, err := models.LoginUserByAccount(testDB, adminUsername, adminPassword, "127.0.0.1")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to obtain admin token: %v\n", err)
		os.Exit(1)
	}
	adminToken = loginResp.Token

	// Run tests
	code := m.Run()

	// Cleanup
	testServer.Close()
	os.RemoveAll(configDir)
	os.Exit(code)
}

// ──────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────

// loginViaModel logs in a user by calling the model directly (bypasses HTTP rate limiter).
// Returns the JWT token string or empty string on failure.
func loginViaModel(username, password string) string {
	resp, err := models.LoginUserByAccount(testDB, username, password, "127.0.0.1")
	if err != nil {
		return ""
	}
	return resp.Token
}

// authGet performs an authenticated GET request using the admin token.
func authGet(url string) *http.Response {
	return authGetWithToken(url, adminToken)
}

// authGetWithToken performs an authenticated GET request with a specific token.
func authGetWithToken(url, token string) *http.Response {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	return resp
}

// authPostJSON performs an authenticated POST request with a JSON body using admin token.
func authPostJSON(url string, payload interface{}) *http.Response {
	return authPostJSONWithToken(url, adminToken, payload)
}

// authPostJSONWithToken performs an authenticated POST request with a specific token.
func authPostJSONWithToken(url, token string, payload interface{}) *http.Response {
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	return resp
}

// noAuthGet performs an unauthenticated GET request.
func noAuthGet(url string) *http.Response {
	resp, err := http.Get(url)
	if err != nil {
		return nil
	}
	return resp
}

// noAuthPostJSON performs an unauthenticated POST request with a JSON body.
func noAuthPostJSON(url string, payload interface{}) *http.Response {
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil
	}
	return resp
}

// parseJSON reads the response body and parses it into a map.
func parseJSON(resp *http.Response) map[string]interface{} {
	defer resp.Body.Close()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

// doRequest is a helper to make an authenticated request with any method.
func doRequest(method, url, token string, body []byte) *http.Response {
	req, _ := http.NewRequest(method, url, bytes.NewReader(body))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	return resp
}

// ──────────────────────────────────────────────
// Module 1: User Auth — Login
// ──────────────────────────────────────────────

// TC-01-01: POST /api/user/account with correct credentials returns 200 + JWT token
func TestLogin_Success(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"username": adminUsername,
		"password": adminPassword,
	})
	resp, err := http.Post(testServer.URL+"/api/user/account", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	token, ok := result["token"].(string)
	if !ok || token == "" {
		t.Fatal("response does not contain a valid 'token' field")
	}

	// Verify additional fields from LoginResponse
	if _, ok := result["refresh_token"]; !ok {
		t.Error("response missing 'refresh_token' field")
	}
	if _, ok := result["expires_at"]; !ok {
		t.Error("response missing 'expires_at' field")
	}
	if _, ok := result["user_id"]; !ok {
		t.Error("response missing 'user_id' field")
	}
	if _, ok := result["username"]; !ok {
		t.Error("response missing 'username' field")
	}
}

// TC-01-02: POST /api/user/account with wrong password returns 401
func TestLogin_WrongPassword(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"username": adminUsername,
		"password": "wrongpassword",
	})
	resp, err := http.Post(testServer.URL+"/api/user/account", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-01-03: POST /api/user/account with non-existent user returns 401
func TestLogin_NonExistentUser(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"username": "nosuchuser",
		"password": "password123",
	})
	resp, err := http.Post(testServer.URL+"/api/user/account", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-01-04: POST /api/user/account with empty body returns 400
func TestLogin_EmptyBody(t *testing.T) {
	resp, err := http.Post(testServer.URL+"/api/user/account", "application/json", bytes.NewReader([]byte("{}")))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}
}

// TC-01-05: Login with missing fields returns 400
// Note: This test uses the model directly because the HTTP endpoint is rate-limited
// (5 req/min) and earlier login tests may have consumed the quota.
func TestLogin_MissingFields(t *testing.T) {
	// Missing password — bind validation should fail
	body, _ := json.Marshal(map[string]string{
		"username": adminUsername,
	})

	// Use httptest.NewRecorder to bypass the rate limiter middleware
	req := httptest.NewRequest("POST", "/api/user/account", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing password, got %d", w.Code)
	}

	// Missing username — bind validation should fail
	body2, _ := json.Marshal(map[string]string{
		"password": adminPassword,
	})
	req2 := httptest.NewRequest("POST", "/api/user/account", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	testRouter.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing username, got %d", w2.Code)
	}
}

// ──────────────────────────────────────────────
// Module 1: User Auth — Token validation
// ──────────────────────────────────────────────

// TC-01-14: GET /api/user (current user info) without token returns 401
func TestGetCurrent_NoToken(t *testing.T) {
	resp := noAuthGet(testServer.URL + "/api/user")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-01-15: GET /api/user with invalid token returns 401
func TestGetCurrent_InvalidToken(t *testing.T) {
	resp := authGetWithToken(testServer.URL+"/api/user", "invalid.token.here")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-01-16: GET /api/user with valid token returns current user info
func TestGetCurrent_WithValidToken(t *testing.T) {
	resp := authGet(testServer.URL + "/api/user")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	result := parseJSON(resp)
	if result["name"] != adminUsername {
		t.Fatalf("expected username %q, got %v", adminUsername, result["name"])
	}
}

// ──────────────────────────────────────────────
// Module 1: User Auth — Logout & blacklist
// ──────────────────────────────────────────────

// TC-01-13: POST /api/user/logout blacklists token; old token returns 401
func TestLogout_BlacklistsToken(t *testing.T) {
	// Create a dedicated logout test user (different from admin) so the JWT
	// cannot accidentally collide with adminToken.
	var user models.User
	if _, err := user.CreateOrUpdateUser(testDB, 0, "logouttestuser", "password123456"); err != nil {
		t.Fatalf("failed to create logout test user: %v", err)
	}

	// Generate a fresh token directly via model (avoids rate limiter)
	freshToken := loginViaModel("logouttestuser", "password123456")
	if freshToken == "" {
		t.Fatal("failed to generate token for logout test")
	}

	// Logout with the fresh token
	req, _ := http.NewRequest("POST", testServer.URL+"/api/user/logout", bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", "Bearer "+freshToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("logout request failed: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected logout to return 200, got %d", resp.StatusCode)
	}

	// Now try to use the same token — should be rejected
	resp2 := authGetWithToken(testServer.URL+"/api/user", freshToken)
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", resp2.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 1: User Auth — Create user
// ──────────────────────────────────────────────

// TC-01-18: POST /api/user (create user) with admin token returns 200
func TestCreateUser_Success(t *testing.T) {
	newUser := map[string]string{
		"username": "newuser01",
		"password": "password123456",
	}
	resp := authPostJSON(testServer.URL+"/api/user", newUser)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	result := parseJSON(resp)
	if result["name"] != "newuser01" {
		t.Fatalf("expected username 'newuser01', got %v", result["name"])
	}
	if _, ok := result["id"]; !ok {
		t.Fatal("response missing 'id' field")
	}
}

// TC-01-19: POST /api/user (create user) with duplicate username returns 409
func TestCreateUser_DuplicateUsername(t *testing.T) {
	newUser := map[string]string{
		"username": "duplicateuser",
		"password": "password123456",
	}

	// Create first time — should succeed
	resp1 := authPostJSON(testServer.URL+"/api/user", newUser)
	resp1.Body.Close()
	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("first create should succeed, got %d", resp1.StatusCode)
	}

	// Create second time — should fail with 409
	resp2 := authPostJSON(testServer.URL+"/api/user", newUser)
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusConflict {
		t.Fatalf("expected status 409 for duplicate, got %d", resp2.StatusCode)
	}
}

// TC-01-25: POST /api/user (create user) with password < 6 chars returns 400
func TestCreateUser_ShortPassword(t *testing.T) {
	newUser := map[string]string{
		"username": "shortpwuser",
		"password": "12345", // only 5 chars
	}
	resp := authPostJSON(testServer.URL+"/api/user", newUser)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400 for short password, got %d", resp.StatusCode)
	}
}

// TC-01-26: POST /api/user (create user) without auth returns 401
func TestCreateUser_NoAuth(t *testing.T) {
	newUser := map[string]string{
		"username": "noauthuser",
		"password": "password123456",
	}
	resp := noAuthPostJSON(testServer.URL+"/api/user", newUser)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 1: User Auth — List & refresh
// ──────────────────────────────────────────────

// TC-01-27: GET /api/user/list with auth returns 200
func TestListUsers_Success(t *testing.T) {
	resp := authGet(testServer.URL + "/api/user/list")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	result := parseJSON(resp)
	if _, ok := result["total"]; !ok {
		t.Fatal("response missing 'total' field")
	}
	if _, ok := result["list"]; !ok {
		t.Fatal("response missing 'list' field")
	}
}

// TC-01-28: POST /api/user/refresh with invalid refresh token returns 401
func TestRefreshToken_InvalidToken(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"refresh_token": "invalid-refresh-token",
	})
	resp, err := http.Post(testServer.URL+"/api/user/refresh", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 1: User Auth — Account lockout
// ──────────────────────────────────────────────

// Test: Account lockout after 5 failed login attempts (uses model directly to avoid rate limit)
func TestLogin_AccountLockout(t *testing.T) {
	// Create a user for lockout testing via model
	var user models.User
	if _, err := user.CreateOrUpdateUser(testDB, 0, "lockoutuser2", "password123456"); err != nil {
		t.Fatalf("failed to create lockout test user: %v", err)
	}

	// Attempt 5 wrong password logins via model (bypasses rate limiter)
	for i := 0; i < 5; i++ {
		_, err := models.LoginUserByAccount(testDB, "lockoutuser2", "wrongpassword", "127.0.0.1")
		if err == nil {
			t.Fatalf("attempt %d: expected error for wrong password", i+1)
		}
	}

	// 6th attempt with correct password should still be locked
	_, err := models.LoginUserByAccount(testDB, "lockoutuser2", "password123456", "127.0.0.1")
	if err == nil {
		t.Fatal("expected error for locked account, got nil")
	}
}

// ──────────────────────────────────────────────
// Module 2: Monitor
// ──────────────────────────────────────────────

// TC-02-39: GET /api/monitor/current without auth returns 401
func TestMonitorCurrent_NoAuth(t *testing.T) {
	resp := noAuthGet(testServer.URL + "/api/monitor/current")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-02-40: GET /api/monitor/current with auth returns 200
func TestMonitorCurrent_WithAuth(t *testing.T) {
	resp := authGet(testServer.URL + "/api/monitor/current")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

// TC-02-41: GET /api/monitor/system with auth returns 200
func TestMonitorSystem_WithAuth(t *testing.T) {
	resp := authGet(testServer.URL + "/api/monitor/system")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 3: File Management
// ──────────────────────────────────────────────

// TC-03-65: GET /api/file without auth returns 401
func TestFile_NoAuth(t *testing.T) {
	resp := noAuthGet(testServer.URL + "/api/file")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-03-66: GET /api/file with auth — should not return 401
func TestFile_WithAuth(t *testing.T) {
	req, _ := http.NewRequest("GET", testServer.URL+"/api/file?path=/", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	// Accept 200 or 500 (path may not be accessible on some OS) but not 401
	if resp.StatusCode == http.StatusUnauthorized {
		t.Fatalf("expected not 401, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 9: Security (Firewall)
// ──────────────────────────────────────────────

// TC-09-27: GET /api/security/status without auth returns 401
func TestSecurityStatus_NoAuth(t *testing.T) {
	resp := noAuthGet(testServer.URL + "/api/security/status")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-09-28: GET /api/security/status with auth returns 200
func TestSecurityStatus_WithAuth(t *testing.T) {
	resp := authGet(testServer.URL + "/api/security/status")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 14: Config
// ──────────────────────────────────────────────

// TC-14-16: POST /api/config without auth returns 401
func TestSetConfig_NoAuth(t *testing.T) {
	payload := map[string]interface{}{
		"key":   "log_level",
		"value": "info",
	}
	resp := noAuthPostJSON(testServer.URL+"/api/config", payload)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-14-17: GET /api/config with auth returns 200
func TestGetConfig_WithAuth(t *testing.T) {
	resp := authGet(testServer.URL + "/api/config")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

// TC-14-18: GET /api/config without auth returns 401
func TestGetConfig_NoAuth(t *testing.T) {
	resp := noAuthGet(testServer.URL + "/api/config")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

// TC-14-19: GET /api/config/capabilities with auth returns 200
func TestConfigCapabilities_WithAuth(t *testing.T) {
	resp := authGet(testServer.URL + "/api/config/capabilities")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// Module 17: General Security — Auth Middleware
// ──────────────────────────────────────────────

// TC-17-01: Multiple endpoints without token all return 401
func TestNoAuthEndpoints_Return401(t *testing.T) {
	endpoints := []struct {
		method string
		path   string
	}{
		{"GET", "/api/user"},
		{"GET", "/api/user/list"},
		{"POST", "/api/user/logout"},
		{"GET", "/api/monitor/current"},
		{"GET", "/api/monitor/list"},
		{"GET", "/api/monitor/system"},
		{"GET", "/api/monitor/processes"},
		{"GET", "/api/monitor/alerts"},
		{"GET", "/api/monitor/alert_config"},
		{"GET", "/api/file"},
		{"GET", "/api/file/root"},
		{"GET", "/api/file/disk"},
		{"GET", "/api/security/status"},
		{"GET", "/api/config"},
		{"GET", "/api/config/version"},
		{"GET", "/api/config/system"},
	}

	for _, ep := range endpoints {
		t.Run(ep.method+"_"+ep.path, func(t *testing.T) {
			var resp *http.Response
			var err error
			if ep.method == "GET" {
				resp, err = http.Get(testServer.URL + ep.path)
			} else {
				resp, err = http.Post(testServer.URL+ep.path, "application/json", bytes.NewReader([]byte("{}")))
			}
			if err != nil {
				t.Fatalf("request to %s failed: %v", ep.path, err)
			}
			resp.Body.Close()

			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("expected 401 for %s %s without auth, got %d", ep.method, ep.path, resp.StatusCode)
			}
		})
	}
}

// TC-17-02: Authorization header with wrong scheme returns 401
func TestAuth_WrongScheme(t *testing.T) {
	req, _ := http.NewRequest("GET", testServer.URL+"/api/user", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong auth scheme, got %d", resp.StatusCode)
	}
}

// TC-17-03: Authorization header with empty Bearer token returns 401
func TestAuth_EmptyBearerToken(t *testing.T) {
	req, _ := http.NewRequest("GET", testServer.URL+"/api/user", nil)
	req.Header.Set("Authorization", "Bearer ")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for empty bearer token, got %d", resp.StatusCode)
	}
}

// TC-17-04: Token from wrong JWT secret is rejected
func TestAuth_WrongJWTSecret(t *testing.T) {
	req, _ := http.NewRequest("GET", testServer.URL+"/api/user", nil)
	req.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxfQ.wrongsignature")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong JWT secret, got %d", resp.StatusCode)
	}
}

// ──────────────────────────────────────────────
// User CRUD — Update, Delete, Change Password
// (Uses model directly for login to avoid rate limiter)
// ──────────────────────────────────────────────

// Test: Update user password with auth returns 200
func TestUpdateUser_PasswordChange(t *testing.T) {
	// Create a user to update
	createResp := authPostJSON(testServer.URL+"/api/user", map[string]string{
		"username": "updatetestuser",
		"password": "original123456",
	})
	createResult := parseJSON(createResp)
	userID := createResult["id"]
	if userID == nil {
		t.Fatal("failed to create user for update test")
	}

	// Update password via API
	body, _ := json.Marshal(map[string]string{
		"password": "newpassword123456",
	})
	resp := doRequest("PUT", fmt.Sprintf("%s/api/user/%v", testServer.URL, userID), adminToken, body)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	// Verify we can login with the new password (via model to avoid rate limiter)
	token := loginViaModel("updatetestuser", "newpassword123456")
	if token == "" {
		t.Fatal("failed to login with updated password")
	}
}

// Test: Delete user with auth returns 200
func TestDeleteUser_Success(t *testing.T) {
	// Create a user to delete
	createResp := authPostJSON(testServer.URL+"/api/user", map[string]string{
		"username": "deletetestuser",
		"password": "password123456",
	})
	createResult := parseJSON(createResp)
	userID := createResult["id"]
	if userID == nil {
		t.Fatal("failed to create user for delete test")
	}

	// Delete user via API
	resp := doRequest("DELETE", fmt.Sprintf("%s/api/user/%v", testServer.URL, userID), adminToken, nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	// Verify deleted user cannot login (via model to avoid rate limiter)
	_, err := models.LoginUserByAccount(testDB, "deletetestuser", "password123456", "127.0.0.1")
	if err == nil {
		t.Fatal("expected error for deleted user login, got nil")
	}
}

// Test: Change own password with valid old password succeeds
func TestChangePassword_Success(t *testing.T) {
	// Create a dedicated user for this test
	authPostJSON(testServer.URL+"/api/user", map[string]string{
		"username": "changepwuser",
		"password": "original123456",
	}).Body.Close()

	// Login via model to get token
	token := loginViaModel("changepwuser", "original123456")
	if token == "" {
		t.Fatal("failed to login as changepwuser")
	}

	// Change password via API
	body, _ := json.Marshal(map[string]string{
		"old_password": "original123456",
		"new_password": "brandnew123456",
	})
	resp := doRequest("PUT", testServer.URL+"/api/user/password", token, body)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	// Verify can login with new password (via model)
	newToken := loginViaModel("changepwuser", "brandnew123456")
	if newToken == "" {
		t.Fatal("failed to login with new password after change")
	}
}

// Test: Change password with wrong old password fails
func TestChangePassword_WrongOldPassword(t *testing.T) {
	// Create a user
	authPostJSON(testServer.URL+"/api/user", map[string]string{
		"username": "wrongoldpwuser",
		"password": "original123456",
	}).Body.Close()

	token := loginViaModel("wrongoldpwuser", "original123456")
	if token == "" {
		t.Fatal("failed to login as wrongoldpwuser")
	}

	body, _ := json.Marshal(map[string]string{
		"old_password": "wrongoldpw",
		"new_password": "brandnew123456",
	})
	resp := doRequest("PUT", testServer.URL+"/api/user/password", token, body)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400 for wrong old password, got %d", resp.StatusCode)
	}
}

// Test: Update username via API
func TestUpdateUser_UsernameChange(t *testing.T) {
	// Create user
	createResp := authPostJSON(testServer.URL+"/api/user", map[string]string{
		"username": "renameuser",
		"password": "password123456",
	})
	createResult := parseJSON(createResp)
	userID := createResult["id"]
	if userID == nil {
		t.Fatal("failed to create user for rename test")
	}

	// Update username
	body, _ := json.Marshal(map[string]string{
		"username": "renameduser",
	})
	resp := doRequest("PUT", fmt.Sprintf("%s/api/user/%v", testServer.URL, userID), adminToken, body)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	result := parseJSON(resp)
	if result["name"] != "renameduser" {
		t.Fatalf("expected username 'renameduser', got %v", result["name"])
	}
}
