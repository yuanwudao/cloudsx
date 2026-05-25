package controllers

import (
	"fmt"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

// SecurityController 安全组控制器
type SecurityController struct {
	db *gorm.DB
}

// NewSecurityController 创建安全组控制器实例
func NewSecurityController(db *gorm.DB) *SecurityController {
	return &SecurityController{db: db}
}

func (fc *SecurityController) writeAuditLog(c *gin.Context, content string) {
	userID, err := utils.GetCurrentUID(c)
	if err != nil {
		return
	}
	_ = models.CreateLogAdmin(fc.db, userID, content)
}

func (fc *SecurityController) getBackend() (utils.FirewallBackend, error) {
	backend := utils.DetectFirewall()
	if backend == nil {
		return nil, fmt.Errorf("未检测到可用的防火墙（firewalld/ufw/iptables）")
	}
	return backend, nil
}

// Status 检测安全组是否可用
func (fc *SecurityController) Status(c *gin.Context) {
	available := runtime.GOOS == "linux"
	firewallType := ""
	firewallInstalled := false
	firewallRunning := false

	if available {
		backend := utils.DetectFirewall()
		if backend != nil {
			firewallInstalled = true
			firewallType = backend.Name()
			firewallRunning = utils.IsFirewallRunning()
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"available":           available,
		"os":                  runtime.GOOS,
		"firewall_type":       firewallType,
		"firewall_installed":  firewallInstalled,
		"firewall_running":    firewallRunning,
	})
}

// StartFirewall 启动防火墙
func (fc *SecurityController) StartFirewall(c *gin.Context) {
	if runtime.GOOS != "linux" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 Linux 系统"})
		return
	}
	if err := utils.StartFirewall(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "启动了防火墙")

	c.JSON(http.StatusOK, gin.H{})
}

// StopFirewall 停止防火墙
func (fc *SecurityController) StopFirewall(c *gin.Context) {
	if runtime.GOOS != "linux" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 Linux 系统"})
		return
	}
	if err := utils.StopFirewall(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fc.writeAuditLog(c, "停止了防火墙")

	c.JSON(http.StatusOK, gin.H{})
}

// AddRuleRequest 添加规则的请求体结构
type AddRuleRequest struct {
	Direction string `json:"direction" binding:"required,oneof=inbound outbound"`
	Protocol  string `json:"protocol" binding:"required,oneof=tcp udp icmp all"`
	Port      int    `json:"port" binding:"omitempty,min=1,max=65535"`
	SourceIP  string `json:"source_ip" binding:"omitempty,ip|cidr"`
	DestIP    string `json:"dest_ip" binding:"omitempty,ip|cidr"`
	Policy    string `json:"policy" binding:"required,oneof=accept drop"`
	Comment   string `json:"comment"`
	Version   string `json:"version" binding:"required,oneof=ipv4 ipv6"`
}

func (req *AddRuleRequest) toRule() utils.Rule {
	return utils.Rule{
		Direction: utils.Direction(req.Direction),
		Protocol:  utils.Protocol(req.Protocol),
		Port:      req.Port,
		SourceIP:  req.SourceIP,
		DestIP:    req.DestIP,
		Policy:    utils.Policy(req.Policy),
		Comment:   req.Comment,
	}
}

// AddRule 添加规则
func (fc *SecurityController) AddRule(c *gin.Context) {
	var req AddRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数: " + err.Error()})
		return
	}

	backend, err := fc.getBackend()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rule := req.toRule()
	if err := backend.AddRule(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "添加规则失败: " + err.Error()})
		return
	}

	fc.writeAuditLog(c, "添加了防火墙规则: "+req.Direction+"/"+req.Protocol)

	c.JSON(http.StatusOK, gin.H{})
}

// DeleteRule 删除规则
func (fc *SecurityController) DeleteRule(c *gin.Context) {
	var req AddRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数: " + err.Error()})
		return
	}

	backend, err := fc.getBackend()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rule := req.toRule()
	if err := backend.DeleteRule(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除规则失败: " + err.Error()})
		return
	}

	fc.writeAuditLog(c, "删除了防火墙规则: "+req.Direction+"/"+req.Protocol)

	c.JSON(http.StatusOK, gin.H{"message": "规则删除成功"})
}

// ListRules 列出规则
func (fc *SecurityController) ListRules(c *gin.Context) {
	direction := c.Param("direction")
	if direction == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定方向参数(direction=inbound或outbound)"})
		return
	}

	var dir utils.Direction
	switch direction {
	case "inbound":
		dir = utils.Inbound
	case "outbound":
		dir = utils.Outbound
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "方向参数无效，必须是inbound或outbound"})
		return
	}

	if !utils.IsFirewallRunning() {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	backend, err := fc.getBackend()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rules, err := backend.ListRules(dir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询规则失败: " + err.Error()})
		return
	}
	if rules == nil {
		rules = []utils.Rule{}
	}

	c.JSON(http.StatusOK, rules)
}

// ClearRules 清空规则
func (fc *SecurityController) ClearRules(c *gin.Context) {
	direction := c.Query("direction")
	if direction == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定方向参数(direction=inbound或outbound)"})
		return
	}

	var dir utils.Direction
	switch direction {
	case "inbound":
		dir = utils.Inbound
	case "outbound":
		dir = utils.Outbound
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "方向参数无效"})
		return
	}

	backend, err := fc.getBackend()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := backend.ClearRules(dir); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清空规则失败: " + err.Error()})
		return
	}

	fc.writeAuditLog(c, "清空了防火墙规则: "+direction)

	c.JSON(http.StatusOK, gin.H{
		"message":   "规则清空成功",
		"direction": direction,
	})
}

// SetDefaultPolicy 设置链的默认策略
func (fc *SecurityController) SetDefaultPolicy(c *gin.Context) {
	type DefaultPolicyRequest struct {
		Direction string `json:"direction" binding:"required,oneof=inbound outbound"`
		Policy    string `json:"policy" binding:"required,oneof=accept drop"`
	}

	var req DefaultPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数: " + err.Error()})
		return
	}

	var dir utils.Direction
	switch req.Direction {
	case "inbound":
		dir = utils.Inbound
	case "outbound":
		dir = utils.Outbound
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "方向参数无效"})
		return
	}

	var pol utils.Policy
	switch req.Policy {
	case "accept":
		pol = utils.Accept
	case "drop":
		pol = utils.Drop
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "策略参数无效，必须是accept或drop"})
		return
	}

	backend, err := fc.getBackend()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := backend.SetDefaultPolicy(dir, pol); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置默认策略失败: " + err.Error()})
		return
	}

	fc.writeAuditLog(c, "设置了防火墙默认策略: "+req.Direction+" "+req.Policy)

	c.JSON(http.StatusOK, gin.H{})
}
