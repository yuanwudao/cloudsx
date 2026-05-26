package controllers

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/config"
	"github.com/nabin13862715183/cloudsx/utils"
)

// DockerController Docker控制器
type DockerController struct {
	mu          sync.Mutex
	helper      *utils.DockerHelper
	lastPingOk  time.Time
	db          *gorm.DB
}

// NewDockerController 创建Docker控制器实例
func NewDockerController(db *gorm.DB) *DockerController {
	return &DockerController{db: db}
}

// getHelper 获取共享的Docker客户端，懒加载+自动重连
func (uc *DockerController) getHelper(c *gin.Context) (*utils.DockerHelper, bool) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	if uc.helper != nil {
		if time.Since(uc.lastPingOk) < 30*time.Second {
			return uc.helper, true
		}
		if uc.helper.Ping() == nil {
			uc.lastPingOk = time.Now()
			return uc.helper, true
		}
		uc.helper.Close()
		uc.helper = nil
	}
	h, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": fmt.Sprintf("Docker服务不可用: %v", err)})
		return nil, false
	}
	uc.helper = h
	uc.lastPingOk = time.Now()
	return uc.helper, true
}

// CreateContainer 创建并启动容器
func (uc *DockerController) CreateContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var request struct {
		Image             string            `json:"image"`
		Name              string            `json:"name"`
		Env               []string          `json:"env"`
		PortMappings      map[string]string `json:"portMappings"`
		Mounts            map[string]string `json:"mounts"`
		Networks          []string          `json:"networks"`
		RestartPolicy     string            `json:"restartPolicy"`
		RestartRetryCount int               `json:"restartRetryCount"`
		MemoryLimit       int64             `json:"memoryLimit"`
		CPULimit          float64           `json:"cpuLimit"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if request.Image == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定镜像名称"})
		return
	}

	if request.Name != "" && !utils.ValidateDockerName(request.Name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器名称"})
		return
	}

	for containerPort, hostPort := range request.PortMappings {
		if !utils.ValidatePortMapping(containerPort) {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("容器端口格式无效 (%s)，应为 端口号/协议 (如 80/tcp)", containerPort)})
			return
		}
		hostNum, err := strconv.Atoi(hostPort)
		if err != nil || hostNum < 1 || hostNum > 65535 {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("主机端口无效 (%s)，必须为1-65535", hostPort)})
			return
		}
	}

	for hostPath, containerPath := range request.Mounts {
		if err := utils.ValidatePath(hostPath); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("挂载主机路径无效 (%s): %v", hostPath, err)})
			return
		}
		if containerPath == "" || !strings.HasPrefix(containerPath, "/") {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("容器路径无效 (%s)，必须为绝对路径", containerPath)})
			return
		}
	}

	containerID, err := helper.CreateContainer(
		request.Image,
		request.Name,
		utils.ContainerCreateOptions{
			Env:               request.Env,
			PortMappings:      request.PortMappings,
			Mounts:            request.Mounts,
			Networks:          request.Networks,
			RestartPolicy:     request.RestartPolicy,
			RestartRetryCount: request.RestartRetryCount,
			MemoryLimit:       request.MemoryLimit,
			CPULimit:          request.CPULimit,
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "创建了容器: "+request.Name+" ("+request.Image+")")
	c.JSON(http.StatusOK, gin.H{"containerID": containerID})
}

// StartContainer 启动容器
func (uc *DockerController) StartContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	err := helper.StartContainer(containerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "启动了容器: "+containerID)
	c.JSON(http.StatusOK, gin.H{})
}

// RenameContainer 重命名容器
func (uc *DockerController) RenameContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	var req struct {
		NewName string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !utils.ValidateDockerName(req.NewName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的新容器名称"})
		return
	}

	if err := helper.RenameContainer(containerID, req.NewName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	utils.WriteAuditLog(uc.db, c, "重命名了容器: "+containerID+" -> "+req.NewName)

	c.JSON(http.StatusOK, gin.H{})
}

// PauseContainer 暂停容器
func (uc *DockerController) PauseContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	if err := helper.PauseContainer(containerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// UnpauseContainer 恢复容器
func (uc *DockerController) UnpauseContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	if err := helper.UnpauseContainer(containerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// PruneContainers 清理已停止的容器
func (uc *DockerController) PruneContainers(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	report, err := helper.PruneContainers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

// ContainerStats 获取容器资源使用统计
func (uc *DockerController) ContainerStats(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	stats, err := helper.ContainerStats(containerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer stats.Body.Close()

	c.Header("Content-Type", "application/json")
	c.Status(http.StatusOK)
	io.Copy(c.Writer, stats.Body)
}

// ListContainers 列出容器
func (uc *DockerController) ListContainers(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	allStr := c.DefaultQuery("all", "false")
	all, err := strconv.ParseBool(allStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'all' 参数"})
		return
	}

	containers, err := helper.ListContainers(all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, containers)
}

// InspectContainer 获取容器详细信息
func (uc *DockerController) InspectContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	result, err := helper.InspectContainer(containerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ContainerLogs 获取容器日志
func (uc *DockerController) ContainerLogs(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	tail := c.DefaultQuery("tail", "100")
	if tail != "all" {
		tailInt, err := strconv.Atoi(tail)
		if err != nil || tailInt < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'tail' 参数，必须为正整数或 'all'"})
			return
		}
	}

	follow, _ := strconv.ParseBool(c.DefaultQuery("follow", "false"))
	since := c.Query("since")
	until := c.Query("until")
	timestamps, _ := strconv.ParseBool(c.DefaultQuery("timestamps", "true"))

	resp, err := helper.ContainerLogs(containerID, utils.ContainerLogsOptions{
		Tail:       tail,
		Follow:     follow,
		Since:      since,
		Until:      until,
		Timestamps: timestamps,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Close()

	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.Status(http.StatusOK)

	reader := bufio.NewReader(resp)
	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(reader, header); err != nil {
			break
		}
		size := binary.BigEndian.Uint32(header[4:8])
		if _, err := io.CopyN(c.Writer, reader, int64(size)); err != nil {
			break
		}
		if follow {
			c.Writer.(http.Flusher).Flush()
		}
	}
}

// StopContainer 停止容器
func (uc *DockerController) StopContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	timeoutStr := c.DefaultQuery("timeout", "10")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil || timeout < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'timeout' 参数"})
		return
	}

	duration := time.Duration(timeout) * time.Second
	err = helper.StopContainer(containerID, &duration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "停止了容器: "+containerID)
	c.JSON(http.StatusOK, gin.H{})
}

// RemoveContainer 删除容器
func (uc *DockerController) RemoveContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	forceStr := c.DefaultQuery("force", "false")
	force, err := strconv.ParseBool(forceStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'force' 参数"})
		return
	}

	err = helper.RemoveContainer(containerID, force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "删除了容器: "+containerID)
	c.JSON(http.StatusOK, gin.H{})
}

// RestartContainer 重启容器
func (uc *DockerController) RestartContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	timeoutStr := c.DefaultQuery("timeout", "10")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil || timeout < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'timeout' 参数"})
		return
	}

	duration := time.Duration(timeout) * time.Second
	err = helper.RestartContainer(containerID, &duration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "重启了容器: "+containerID)
	c.JSON(http.StatusOK, gin.H{})
}

// PullImageRequest 定义拉取镜像请求体的结构体
type PullImageRequest struct {
	Image string `json:"image"`
}

// PullImage 拉取镜像
func (uc *DockerController) PullImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req PullImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("入参错误: %v", err)})
		return
	}

	image := req.Image
	if image == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定镜像名称"})
		return
	}

	resp, err := helper.PullImage(image)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Close()
	utils.WriteAuditLog(uc.db, c, "拉取了镜像: "+image)

	c.Header("Content-Type", "application/json")
	c.Status(http.StatusOK)
	io.Copy(c.Writer, resp)
}

// ListImages 列出镜像
func (uc *DockerController) ListImages(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	allStr := c.DefaultQuery("all", "false")
	all, err := strconv.ParseBool(allStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'all' 参数"})
		return
	}

	images, err := helper.ListImages(all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, images)
}

// RemoveImage 删除镜像
func (uc *DockerController) RemoveImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	imageID := c.Param("id")
	if !utils.ValidateContainerRef(imageID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的镜像ID"})
		return
	}

	forceStr := c.DefaultQuery("force", "false")
	force, err := strconv.ParseBool(forceStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'force' 参数"})
		return
	}

	err = helper.RemoveImage(imageID, force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "删除了镜像: "+imageID)
	c.JSON(http.StatusOK, gin.H{})
}

// BuildImage 构建镜像
func (uc *DockerController) BuildImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var request struct {
		ContextDir string `json:"dir"`
		Tag        string `json:"tag"`
		Dockerfile string `json:"dockerfile"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if request.ContextDir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定构建目录"})
		return
	}
	if err := utils.ValidatePath(request.ContextDir); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("目录路径无效: %v", err)})
		return
	}
	if request.Tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定镜像标签"})
		return
	}

	resp, err := helper.BuildImage(request.ContextDir, request.Tag, request.Dockerfile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Close()
	utils.WriteAuditLog(uc.db, c, "构建了镜像: "+request.Tag)

	c.Header("Content-Type", "application/json")
	c.Status(http.StatusOK)
	io.Copy(c.Writer, resp)
}

// TagImage 为镜像添加标签
func (uc *DockerController) TagImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		Image  string `json:"image" binding:"required"`
		NewTag string `json:"tag" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := helper.TagImage(req.Image, req.NewTag); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	utils.WriteAuditLog(uc.db, c, "标记了镜像: "+req.Image+" -> "+req.NewTag)
	}

	c.JSON(http.StatusOK, gin.H{})
}

// SearchImages 搜索镜像
func (uc *DockerController) SearchImages(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	term := c.Query("term")
	if term == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定搜索关键词"})
		return
	}

	results, err := helper.SearchImages(term)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

// PruneImages 清理悬空镜像
func (uc *DockerController) PruneImages(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	report, err := helper.PruneImages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

// CreateNetwork 创建网络
func (uc *DockerController) CreateNetwork(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var request struct {
		Name    string `json:"name"`
		Driver  string `json:"driver"`
		Subnet  string `json:"subnet"`
		Gateway string `json:"gateway"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !utils.ValidateDockerName(request.Name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的网络名称"})
		return
	}

	if request.Driver == "" {
		request.Driver = "bridge"
	}

	if err := utils.ValidateCIDR(request.Subnet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("子网格式无效: %v", err)})
		return
	}
	if err := utils.ValidateIP(request.Gateway); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("网关地址无效: %v", err)})
		return
	}

	networkID, err := helper.CreateNetwork(request.Name, request.Driver, request.Subnet, request.Gateway)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "创建了网络: "+request.Name)
	c.JSON(http.StatusOK, gin.H{"id": networkID})
}

// ListNetworks 列出网络
func (uc *DockerController) ListNetworks(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	networks, err := helper.ListNetworks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, networks)
}

// RemoveNetwork 删除网络
func (uc *DockerController) RemoveNetwork(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	networkID := c.Param("id")
	if !utils.ValidateContainerRef(networkID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的网络ID"})
		return
	}

	err := helper.RemoveNetwork(networkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	utils.WriteAuditLog(uc.db, c, "删除了网络: "+networkID)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ConnectContainerToNetwork 将容器连接到网络
func (uc *DockerController) ConnectContainerToNetwork(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		ContainerID string `json:"container"`
		NetworkID   string `json:"network"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !utils.ValidateContainerRef(req.ContainerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}
	if !utils.ValidateContainerRef(req.NetworkID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的网络ID"})
		return
	}

	err := helper.ConnectContainerToNetwork(req.ContainerID, req.NetworkID)
	if err != nil {
	utils.WriteAuditLog(uc.db, c, "断开了容器网络: "+req.ContainerID+" <-> "+req.NetworkID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// DisconnectContainerFromNetwork 将容器从网络断开
func (uc *DockerController) DisconnectContainerFromNetwork(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		ContainerID string `json:"container"`
		NetworkID   string `json:"network"`
		Force       bool   `json:"force"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !utils.ValidateContainerRef(req.ContainerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}
	if !utils.ValidateContainerRef(req.NetworkID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的网络ID"})
		return
	}

	err := helper.DisconnectContainerFromNetwork(req.ContainerID, req.NetworkID, req.Force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// InspectNetwork 获取网络详细信息
func (uc *DockerController) InspectNetwork(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	networkID := c.Param("id")
	if !utils.ValidateContainerRef(networkID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的网络ID"})
		return
	}

	networkInfo, err := helper.InspectNetwork(networkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, networkInfo)
}

// TarDirectory 将目录打包为tar包并下载（不需要Docker客户端）
func (uc *DockerController) TarDirectory(c *gin.Context) {
	var req struct {
		Path string `json:"path"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dir := req.Path
	if dir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定打包目录"})
		return
	}
	if err := utils.ValidatePath(dir); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("目录路径无效: %v", err)})
		return
	}

	tarReader, err := utils.TarDirectory(dir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("打包目录失败: %v", err)})
		return
	}
	defer tarReader.Close()

	c.Header("Content-Type", "application/x-tar")
	c.Header("Content-Disposition", "attachment; filename=archive.tar")
	io.Copy(c.Writer, tarReader)
}

// GetVolumes 获取容器的挂载信息
func (uc *DockerController) GetVolumes(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	id := c.Param("id")
	if !utils.ValidateContainerRef(id) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	result, err := helper.GetContainerMounts(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// AddBindVolume 向容器添加绑定挂载
func (uc *DockerController) AddBindVolume(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		SourcePath string `json:"source"`
		TargetPath string `json:"target"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.SourcePath == "" || req.TargetPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "源路径和目标路径不能为空"})
		return
	}

	if err := utils.ValidatePath(req.SourcePath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("源路径无效: %v", err)})
		return
	}

	if !strings.HasPrefix(req.TargetPath, "/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "容器路径必须为绝对路径"})
		return
	}

	id := c.Param("id")
	if !utils.ValidateContainerRef(id) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	err := helper.AddContainerMount(id, req.SourcePath, req.TargetPath)
	utils.WriteAuditLog(uc.db, c, "删除了容器挂载: "+id+": "+req.TargetPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// DeleteBindVolume 从容器移除挂载绑定卷
func (uc *DockerController) DeleteBindVolume(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		TargetPath string `json:"target"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TargetPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标路径不能为空"})
		return
	}

	id := c.Param("id")
	if !utils.ValidateContainerRef(id) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	err := helper.RemoveContainerMount(id, req.TargetPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// CreateVolume 创建卷
func (uc *DockerController) CreateVolume(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		Name    string            `json:"name"`
		Driver  string            `json:"driver"`
		Options map[string]string `json:"options"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !utils.ValidateDockerName(req.Name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的卷名称"})
		return
	}

	if req.Driver == "" {
		req.Driver = "local"
	}

	result, err := helper.CreateVolume(req.Name, req.Driver, req.Options)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "创建了卷: "+req.Name)
	c.JSON(http.StatusOK, result)
}

// RemoveVolume 删除卷
func (uc *DockerController) RemoveVolume(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	name := c.Param("name")
	if !utils.ValidateDockerName(name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的卷名称"})
		return
	}

	forceStr := c.DefaultQuery("force", "false")
	force, err := strconv.ParseBool(forceStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 'force' 参数"})
		return
	}
	utils.WriteAuditLog(uc.db, c, "删除了卷: "+name)

	err = helper.RemoveVolume(name, force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ListVolumes 获取所有卷
func (uc *DockerController) ListVolumes(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	result, err := helper.ListVolumes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// InspectVolume 获取卷详情
func (uc *DockerController) InspectVolume(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	name := c.Param("name")
	if !utils.ValidateDockerName(name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的卷名称"})
		return
	}

	result, err := helper.InspectVolume(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// PruneVolumes 清理未使用的卷
func (uc *DockerController) PruneVolumes(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	report, err := helper.PruneVolumes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

// ExportImage 将镜像导出为tar文件
func (uc *DockerController) ExportImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		Image string `json:"image" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cfg := config.Get()
	if cfg == nil || cfg.Data == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
		return
	}

	imageDir := filepath.Join(cfg.Data, "images")
	filename := utils.SanitizeFilename(strings.ReplaceAll(req.Image, ":", "-")) + ".tar"
	imagePath := filepath.Join(imageDir, filename)

	if _, err := os.Stat(imageDir); os.IsNotExist(err) {
		if err := os.MkdirAll(imageDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建镜像保存目录失败" + err.Error()})
			return
		}
	}

	err := helper.ExportImage(req.Image, imagePath)
	if err != nil {
		os.Remove(imagePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "导出了镜像: "+req.Image)
	c.JSON(http.StatusOK, gin.H{"path": imagePath})
}

// ImportImage 从tar文件导入镜像
func (uc *DockerController) ImportImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		Path  string `json:"path" binding:"required"`
		Image string `json:"image" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidatePath(req.Path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件路径无效: %v", err)})
		return
	}
	repository, tag := helper.ParseImageReference(req.Image)
	err := helper.ImportImage(req.Path, repository, tag)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "导入了镜像: "+req.Image+" from "+req.Path)
	c.JSON(http.StatusOK, gin.H{})
}

// ExportContainer 将容器文件系统导出为tar文件
func (uc *DockerController) ExportContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		ID   string `json:"id" binding:"required"`
		Name string `json:"name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !utils.ValidateContainerRef(req.ID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	cfg := config.Get()
	if cfg == nil || cfg.Data == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
		return
	}

	containerDir := filepath.Join(cfg.Data, "containers")
	filename := utils.SanitizeFilename(req.Name)
	if filename == "" {
		filename = utils.SanitizeFilename(req.ID)
	}
	filename = filename + ".tar"
	containerPath := filepath.Join(containerDir, filename)

	if _, err := os.Stat(containerDir); os.IsNotExist(err) {
		if err := os.MkdirAll(containerDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建容器导出目录失败: " + err.Error()})
			return
		}
	}

	err := helper.ExportContainer(req.ID, containerPath)
	if err != nil {
		os.Remove(containerPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"path": containerPath})
}

// LoadImage 从docker save导出的tar文件加载镜像
func (uc *DockerController) LoadImage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		Path string `json:"path" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidatePath(req.Path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件路径无效: %v", err)})
	utils.WriteAuditLog(uc.db, c, "加载了镜像: "+req.Path)
		return
	}

	err := helper.LoadImage(req.Path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// GetConfig 获取Docker的配置信息
func (uc *DockerController) GetConfig(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	result, err := helper.GetDockerCompleteConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ------------------------------ 容器扩展操作 ------------------------------

// ExecCreate 在容器内创建执行实例
func (uc *DockerController) ExecCreate(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	var req struct {
		Cmd        []string `json:"cmd"`
		Env        []string `json:"env"`
		User       string   `json:"user"`
		WorkingDir string   `json:"workingDir"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.Cmd) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "命令不能为空"})
		return
	}

	execID, err := helper.ExecCreate(containerID, utils.ExecCreateOptions{
		Cmd:          req.Cmd,
		Env:          req.Env,
		User:         req.User,
		WorkingDir:   req.WorkingDir,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"execId": execID})
}

// ExecStart 开始执行并返回输出
func (uc *DockerController) ExecStart(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	execID := c.Param("execId")
	if !utils.ValidateContainerRef(execID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的执行ID"})
		return
	}

	conn, err := helper.ExecStart(execID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer conn.Close()

	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.Status(http.StatusOK)

	scanner := bufio.NewScanner(conn.Reader)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		c.Writer.Write(scanner.Bytes())
		c.Writer.Write([]byte("\n"))
		if _, ok := c.Writer.(http.Flusher); ok {
			c.Writer.(http.Flusher).Flush()
		}
	}
}

// ExecInspect 获取执行实例状态
func (uc *DockerController) ExecInspect(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	execID := c.Param("execId")
	if !utils.ValidateContainerRef(execID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的执行ID"})
		return
	}

	result, err := helper.ExecInspect(execID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// CommitContainer 将容器提交为新镜像
func (uc *DockerController) CommitContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	var req struct {
		Repository string   `json:"repository"`
		Tag        string   `json:"tag"`
		Comment    string   `json:"comment"`
		Author     string   `json:"author"`
		Changes    []string `json:"changes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Repository == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仓库名称不能为空"})
		return
	}

	imageID, err := helper.CommitContainer(containerID, req.Repository, req.Tag, req.Comment, req.Author, req.Changes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "提交了容器为新镜像: "+containerID+" -> "+req.Repository)
	c.JSON(http.StatusOK, gin.H{"imageId": imageID})
}

// TopContainer 获取容器内进程列表
func (uc *DockerController) TopContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	psArgs := c.DefaultQuery("ps_args", "")
	result, err := helper.TopContainer(containerID, psArgs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// CopyFromContainer 从容器复制文件到主机
func (uc *DockerController) CopyFromContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	var req struct {
		SourcePath string `json:"source" binding:"required"`
		DestPath   string `json:"dest" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidatePath(req.DestPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("目标路径无效: %v", err)})
		return
	}

	stat, err := helper.CopyFromContainer(containerID, req.SourcePath, req.DestPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"path": stat.Name, "size": stat.Size, "mode": stat.Mode.String()})
}

// CopyToContainer 从主机复制文件到容器
func (uc *DockerController) CopyToContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	var req struct {
		SourcePath string `json:"source" binding:"required"`
		DestPath   string `json:"dest" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := utils.ValidatePath(req.SourcePath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("源路径无效: %v", err)})
		return
	}

	if !strings.HasPrefix(req.DestPath, "/") {
	utils.WriteAuditLog(uc.db, c, "复制文件到容器: "+containerID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "容器目标路径必须为绝对路径"})
		return
	}

	err := helper.CopyToContainer(containerID, req.SourcePath, req.DestPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ImageHistory 获取镜像构建历史
func (uc *DockerController) ImageHistory(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	imageID := c.Param("id")
	if !utils.ValidateContainerRef(imageID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的镜像ID"})
		return
	}

	result, err := helper.ImageHistory(imageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// PullImageWithAuth 拉取镜像（支持私有仓库认证）
func (uc *DockerController) PullImageWithAuth(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	var req struct {
		Image    string `json:"image"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Image == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定镜像名称"})
		return
	}

	resp, err := helper.PullImageWithAuth(req.Image, req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Close()
	utils.WriteAuditLog(uc.db, c, "拉取了镜像(认证): "+req.Image)

	c.Header("Content-Type", "application/json")
	c.Status(http.StatusOK)
	io.Copy(c.Writer, resp)
}

// UpdateContainerResources 热更新容器资源限制
func (uc *DockerController) UpdateContainerResources(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	var req struct {
		MemoryLimit int64   `json:"memoryLimit"`
		CPULimit    float64 `json:"cpuLimit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	utils.WriteAuditLog(uc.db, c, "更新了容器资源限制: "+containerID)
	if req.MemoryLimit < 0 || req.CPULimit < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "资源限制不能为负数"})
		return
	}

	err := helper.UpdateContainerResources(containerID, req.MemoryLimit, req.CPULimit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// WaitContainer 等待容器停止
func (uc *DockerController) WaitContainer(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	containerID := c.Param("id")
	if !utils.ValidateContainerRef(containerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的容器ID"})
		return
	}

	timeoutSec := 300
	if ts := c.Query("timeout"); ts != "" {
		if v, err := strconv.Atoi(ts); err == nil && v > 0 {
			timeoutSec = v
		}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	exitCode, err := helper.WaitContainer(ctx, containerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"exitCode": exitCode})
}

// DockerEvents 获取 Docker 事件流（SSE 推送）
func (uc *DockerController) DockerEvents(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	since := c.Query("since")
	until := c.Query("until")

	msgChan, errChan := helper.DockerEvents(c.Request.Context(), since, until)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Status(http.StatusOK)

	c.Stream(func(w io.Writer) bool {
		select {
		case msg, ok := <-msgChan:
			if !ok {
				return false
			}
			data, _ := json.Marshal(msg)
			c.SSEvent("docker-event", string(data))
			return true
		case err, ok := <-errChan:
			if ok && err != nil {
				errData, _ := json.Marshal(gin.H{"error": err.Error()})
				c.SSEvent("docker-error", string(errData))
			}
			return false
		case <-c.Request.Context().Done():
			return false
		}
	})
}

// DiskUsage 获取 Docker 磁盘使用情况
func (uc *DockerController) DiskUsage(c *gin.Context) {
	helper, ok := uc.getHelper(c)
	if !ok {
		return
	}

	result, err := helper.DiskUsage()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
