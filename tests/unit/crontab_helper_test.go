package tests

import (
	"strings"
	"testing"

	"github.com/nabin13862715183/cloudsx/utils"
)

// ========== ValidateTaskName ==========

func TestValidateTaskName_Valid(t *testing.T) {
	validNames := []string{
		"my_task",
		"task123",
		"TaskName",
		"a",
		"task_with_underscores",
		"ABC123",
		strings.Repeat("a", 64),
	}
	for _, name := range validNames {
		if err := utils.ValidateTaskName(name); err != nil {
			t.Errorf("Expected %q to be valid, got error: %v", name, err)
		}
	}
}

func TestValidateTaskName_Empty(t *testing.T) {
	err := utils.ValidateTaskName("")
	if err == nil {
		t.Fatal("Expected error for empty task name, got nil")
	}
}

func TestValidateTaskName_Invalid(t *testing.T) {
	invalidNames := []string{
		"task-name",
		"task name",
		"task.name",
		"task@name",
		strings.Repeat("a", 65),
	}
	for _, name := range invalidNames {
		if err := utils.ValidateTaskName(name); err == nil {
			t.Errorf("Expected %q to be invalid, got nil", name)
		}
	}
}

// ========== ValidateCronSchedule ==========

func TestValidateCronSchedule_Valid(t *testing.T) {
	validSchedules := []string{
		"* * * * *",
		"0 0 * * *",
		"30 4 * * 0",
		"0 0 1 1 *",
		"*/5 * * * *",
		"0 */2 * * *",
		"1,15 0 * * *",
		"0 0 1-15 * *",
		"0 0 * * 1-5",
	}
	for _, schedule := range validSchedules {
		if err := utils.ValidateCronSchedule(schedule); err != nil {
			t.Errorf("Expected schedule %q to be valid, got error: %v", schedule, err)
		}
	}
}

func TestValidateCronSchedule_Shortcuts(t *testing.T) {
	shortcuts := []string{"@reboot", "@yearly", "@annually", "@monthly", "@weekly", "@daily", "@hourly"}
	for _, s := range shortcuts {
		if err := utils.ValidateCronSchedule(s); err != nil {
			t.Errorf("Expected shortcut %q to be valid, got error: %v", s, err)
		}
	}
}

func TestValidateCronSchedule_Empty(t *testing.T) {
	err := utils.ValidateCronSchedule("")
	if err == nil {
		t.Fatal("Expected error for empty schedule, got nil")
	}
}

func TestValidateCronSchedule_IllegalChars(t *testing.T) {
	illegalSchedules := []string{
		"0 0 * * *\n",
		"0 0 * * *\r",
		"0 0 * * *\x00",
	}
	for _, s := range illegalSchedules {
		err := utils.ValidateCronSchedule(s)
		if err == nil {
			t.Errorf("Expected error for schedule with illegal chars, got nil")
		}
	}
}

func TestValidateCronSchedule_WrongFieldCount(t *testing.T) {
	wrongSchedules := []string{
		"* * *",
		"* * * * * *",
		"0 0 * *",
		"0 0 0 0 0 0",
	}
	for _, s := range wrongSchedules {
		err := utils.ValidateCronSchedule(s)
		if err == nil {
			t.Errorf("Expected error for wrong field count %q, got nil", s)
		}
	}
}

func TestValidateCronSchedule_OutOfRange(t *testing.T) {
	outOfRange := []struct {
		schedule string
		desc     string
	}{
		{"60 * * * *", "minute out of range"},
		{"* 24 * * *", "hour out of range"},
		{"* * 0 * *", "day out of range (min 1)"},
		{"* * * 13 *", "month out of range"},
		{"* * * * 8", "weekday out of range"},
	}
	for _, tt := range outOfRange {
		err := utils.ValidateCronSchedule(tt.schedule)
		if err == nil {
			t.Errorf("Expected error for %s (%s), got nil", tt.desc, tt.schedule)
		}
	}
}

// ========== ValidateCommand ==========

func TestValidateCommand_Valid(t *testing.T) {
	validCmds := []string{
		"echo hello",
		"/usr/bin/python script.py",
		"curl -s https://example.com",
	}
	for _, cmd := range validCmds {
		if err := utils.ValidateCommand(cmd); err != nil {
			t.Errorf("Expected command %q to be valid, got error: %v", cmd, err)
		}
	}
}

func TestValidateCommand_Empty(t *testing.T) {
	err := utils.ValidateCommand("")
	if err == nil {
		t.Fatal("Expected error for empty command, got nil")
	}
}

func TestValidateCommand_IllegalChars(t *testing.T) {
	illegalCmds := []string{
		"echo hello\nworld",
		"echo hello\rworld",
		"echo hello\x00world",
	}
	for _, cmd := range illegalCmds {
		err := utils.ValidateCommand(cmd)
		if err == nil {
			t.Errorf("Expected error for command with illegal chars, got nil")
		}
	}
}

// ========== ValidateTask ==========

func TestValidateTask_ValidTask(t *testing.T) {
	task := utils.Task{
		Name:        "backup_task",
		Description: "Daily backup",
		Command:     "/usr/bin/backup.sh",
		Schedule:    "0 2 * * *",
		Timeout:     3600,
	}
	if err := utils.ValidateTask(task); err != nil {
		t.Fatalf("Expected valid task, got error: %v", err)
	}
}

func TestValidateTask_InvalidName(t *testing.T) {
	task := utils.Task{
		Name:     "invalid-name",
		Command:  "echo hello",
		Schedule: "* * * * *",
	}
	err := utils.ValidateTask(task)
	if err == nil {
		t.Fatal("Expected error for invalid task name, got nil")
	}
}

func TestValidateTask_InvalidSchedule(t *testing.T) {
	task := utils.Task{
		Name:     "valid_task",
		Command:  "echo hello",
		Schedule: "invalid",
	}
	err := utils.ValidateTask(task)
	if err == nil {
		t.Fatal("Expected error for invalid schedule, got nil")
	}
}

func TestValidateTask_EmptyCommand(t *testing.T) {
	task := utils.Task{
		Name:     "valid_task",
		Command:  "",
		Schedule: "* * * * *",
	}
	err := utils.ValidateTask(task)
	if err == nil {
		t.Fatal("Expected error for empty command, got nil")
	}
}

func TestValidateTask_NegativeTimeout(t *testing.T) {
	task := utils.Task{
		Name:     "valid_task",
		Command:  "echo hello",
		Schedule: "* * * * *",
		Timeout:  -1,
	}
	err := utils.ValidateTask(task)
	if err == nil {
		t.Fatal("Expected error for negative timeout, got nil")
	}
}

func TestValidateTask_EnvWithIllegalChars(t *testing.T) {
	task := utils.Task{
		Name:     "valid_task",
		Command:  "echo hello",
		Schedule: "* * * * *",
		Env:      "FOO=bar\nbaz",
	}
	err := utils.ValidateTask(task)
	if err == nil {
		t.Fatal("Expected error for env with newline, got nil")
	}
}

// ========== Task struct ==========

func TestTask_Fields(t *testing.T) {
	task := utils.Task{
		Name:        "test_task",
		Description: "A test task",
		Command:     "echo test",
		Schedule:    "* * * * *",
		Disabled:    true,
		Timeout:     60,
		Env:         "FOO=bar",
	}
	if task.Name != "test_task" {
		t.Fatalf("Expected Name 'test_task', got '%s'", task.Name)
	}
	if !task.Disabled {
		t.Fatal("Expected Disabled to be true")
	}
	if task.Timeout != 60 {
		t.Fatalf("Expected Timeout 60, got %d", task.Timeout)
	}
	if task.Env != "FOO=bar" {
		t.Fatalf("Expected Env 'FOO=bar', got '%s'", task.Env)
	}
}

// ========== CronManager ==========

func TestNewCronManager(t *testing.T) {
	cm := utils.NewCronManager()
	if cm == nil {
		t.Fatal("Expected non-nil CronManager")
	}
}

// ========== Cron field validation edge cases ==========

func TestValidateCronSchedule_StepSyntax(t *testing.T) {
	stepSchedules := []string{
		"*/5 * * * *",
		"0 */2 * * *",
		"0 0 */3 * *",
	}
	for _, s := range stepSchedules {
		if err := utils.ValidateCronSchedule(s); err != nil {
			t.Errorf("Expected step schedule %q to be valid, got: %v", s, err)
		}
	}
}

func TestValidateCronSchedule_StepZero(t *testing.T) {
	err := utils.ValidateCronSchedule("*/0 * * * *")
	if err == nil {
		t.Fatal("Expected error for step value 0, got nil")
	}
}

func TestValidateCronSchedule_CommaList(t *testing.T) {
	err := utils.ValidateCronSchedule("0,15,30,45 * * * *")
	if err != nil {
		t.Fatalf("Expected comma list to be valid, got: %v", err)
	}
}

func TestValidateCronSchedule_Range(t *testing.T) {
	err := utils.ValidateCronSchedule("0 9-17 * * *")
	if err != nil {
		t.Fatalf("Expected range to be valid, got: %v", err)
	}
}

func TestValidateCronSchedule_RangeInvalid(t *testing.T) {
	err := utils.ValidateCronSchedule("0 23-1 * * *")
	if err == nil {
		t.Fatal("Expected error for reversed range, got nil")
	}
}

func TestValidateCronSchedule_SundayBothValues(t *testing.T) {
	schedules := []string{
		"* * * * 0",
		"* * * * 7",
	}
	for _, s := range schedules {
		if err := utils.ValidateCronSchedule(s); err != nil {
			t.Errorf("Expected Sunday schedule %q to be valid, got: %v", s, err)
		}
	}
}
