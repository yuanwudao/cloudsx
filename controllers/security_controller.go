package controllers

import (
    "net/http"
    "runtime"

    "github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
)

// SecurityController 安全组控制器
type SecurityController struct {}

// NewSecurityController 创建安全组控制器实例
func NewSecurityController() *SecurityController {
    return &SecurityController{}
}

// Status 检测安全组是否可用
func (fc *SecurityController) Status(c *gin.Context) {
	available := runtime.GOOS == "linux"
	c.JSON(http.StatusOK, gin.H{
		"available": available,
		"os":        runtime.GOOS,
	})
}

// AddRuleRequest 添加规则的请求体结构
type AddRuleRequest struct {
	Direction string `json:"direction" binding:"required,oneof=inbound outbound"` // 入站/出站
	Protocol  string `json:"protocol" binding:"required,oneof=tcp udp icmp all"`  // 协议类型
	Port      int    `json:"port" binding:"omitempty,min=1,max=65535"`            // 端口（可选）
	SourceIP  string `json:"source_ip" binding:"omitempty,ip_addr|cidr"`          // 源IP（可选，支持CIDR）
	DestIP    string `json:"dest_ip" binding:"omitempty,ip_addr|cidr"`            // 目标IP（可选）
	Policy    string `json:"policy" binding:"required,oneof=accept drop"`         // 动作
	Comment   string `json:"comment"`                                             // 备注（可选）
	Version   string `json:"version" binding:"required,oneof=ipv4 ipv6"`          // ipv4/ipv6
}

// 转换请求体到安全组规则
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

	sgController, err := utils.NewIPTablesSecurityGroup(req.Version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "初始化 iptables 控制器失败: " + err.Error()})
		return
	}

	rule := req.toRule()
	if err := sgController.AddRule(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "添加规则失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// DeleteRule 删除规则
func (fc *SecurityController) DeleteRule(c *gin.Context) {
	var req AddRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数: " + err.Error()})
		return
	}

	sgController, err := utils.NewIPTablesSecurityGroup(req.Version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "初始化 iptables 控制器失败: " + err.Error()})
		return
	}

	rule := req.toRule()
	if err := sgController.DeleteRule(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除规则失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "规则删除成功"})
}

// ListRules 列出规则
func (fc *SecurityController) ListRules(c *gin.Context) {
	direction := c.Param("direction")
	if direction == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定方向参数(direction=inbound或outbound)"})
		return
	}

	version := c.Query("version")
	if version == "" {
		version = "ipv4"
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

	sgController, err := utils.NewIPTablesSecurityGroup(version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "初始化 iptables 控制器失败: " + err.Error()})
		return
	}

	rules, err := sgController.ListRules(dir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询规则失败: " + err.Error()})
		return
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

	version := c.Query("version")
	if version == "" {
		version = "ipv4"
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

	sgController, err := utils.NewIPTablesSecurityGroup(version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "初始化 iptables 控制器失败: " + err.Error()})
		return
	}

	if err := sgController.ClearRules(dir); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清空规则失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "规则清空成功",
		"direction": direction,
	})
}

// SetDefaultPolicy 设置链的默认策略
func (fc *SecurityController) SetDefaultPolicy(c *gin.Context) {
	type DefaltPolicyRequest struct {
		Direction string `json:"direction" binding:"required,oneof=inbound outbound"`
		Policy    string `json:"policy" binding:"required,oneof=accept drop"`
		Version   string `json:"version" binding:"required,oneof=ipv4 ipv6"`
	}

	var req DefaltPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数: " + err.Error()})
		return
	}
	
	if req.Direction == "" || req.Policy == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供方向(direction)和策略(policy)参数"})
		return
	}

	direction := utils.Direction(req.Direction)
	policy := utils.Policy(req.Policy)

	// 验证参数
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

	var pol utils.Policy
	switch policy {
	case "accept":
		pol = utils.Accept
	case "drop":
		pol = utils.Drop
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "策略参数无效，必须是accept或drop"})
		return
	}

	sgController, err := utils.NewIPTablesSecurityGroup(req.Version)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "初始化 iptables 控制器失败: " + err.Error()})
		return
	}

	if err := sgController.SetDefaultPolicy(dir, pol); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置默认策略失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}