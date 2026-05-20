package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"path/filepath"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
	"github.com/nabin13862715183/cloudsx/config"
)

// DockerController Docker控制器
type DockerController struct{}

// NewDockerController 创建Docker控制器实例
func NewDockerController() *DockerController {
	return &DockerController{}
}

// CreateContainer 创建并启动容器
func (uc *DockerController) CreateContainer(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var request struct {
		Image        string            `json:"image"`
		Name         string            `json:"name"`
		Env          []string          `json:"env"`
		PortMappings map[string]string `json:"portMappings"`
		Mounts       map[string]string `json:"mounts"`
		Networks     []string          `json:"networks"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	containerID, err := helper.CreateContainer(
		request.Image,
		request.Name,
		request.Env,
		request.PortMappings,
		request.Mounts,
		request.Networks,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"containerID": containerID})
}

// ListContainers 列出容器
func (uc *DockerController) ListContainers(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	allStr := c.DefaultQuery("all", "false")
	all, err := strconv.ParseBool(allStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'all' parameter"})
		return
	}

	containers, err := helper.ListContainers(all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, containers)
}

// StopContainer 停止容器
func (uc *DockerController) StopContainer(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	containerID := c.Param("id")
	timeoutStr := c.DefaultQuery("timeout", "10")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'timeout' parameter"})
		return
	}

	duration := time.Duration(timeout) * time.Second
	err = helper.StopContainer(containerID, &duration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// RemoveContainer 删除容器
func (uc *DockerController) RemoveContainer(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	containerID := c.Param("id")
	forceStr := c.DefaultQuery("force", "false")
	force, err := strconv.ParseBool(forceStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'force' parameter"})
		return
	}

	err = helper.RemoveContainer(containerID, force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// RestartContainer 重启容器
func (uc *DockerController) RestartContainer(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	containerID := c.Param("id")
	timeoutStr := c.DefaultQuery("timeout", "10")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'timeout' parameter"})
		return
	}

	duration := time.Duration(timeout) * time.Second
	err = helper.RestartContainer(containerID, &duration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// PullImageRequest 定义拉取镜像请求体的结构体
type PullImageRequest struct {
	Image string `json:"image"`
}

// PullImage 拉取镜像
func (uc *DockerController) PullImage(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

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

	err = helper.PullImage(image)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ListImages 列出镜像
func (uc *DockerController) ListImages(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	allStr := c.DefaultQuery("all", "false")
	all, err := strconv.ParseBool(allStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'all' parameter"})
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
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	imageID := c.Param("id")
	forceStr := c.DefaultQuery("force", "false")
	force, err := strconv.ParseBool(forceStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'force' parameter"})
		return
	}

	err = helper.RemoveImage(imageID, force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// BuildImage 构建镜像
func (uc *DockerController) BuildImage(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var request struct {
		ContextDir string `json:"dir"`
		Tag        string `json:"tag"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = helper.BuildImage(request.ContextDir, request.Tag)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// CreateNetwork 创建网络
func (uc *DockerController) CreateNetwork(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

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

	err = helper.CreateNetwork(request.Name, request.Driver, request.Subnet, request.Gateway)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ListNetworks 列出网络
func (uc *DockerController) ListNetworks(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	networks, err := helper.ListNetworks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, networks)
}

// RemoveNetwork 删除网络
func (uc *DockerController) RemoveNetwork(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	networkID := c.Param("id")
	err = helper.RemoveNetwork(networkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ConnectContainerToNetwork 将容器连接到网络
func (uc *DockerController) ConnectContainerToNetwork(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		ContainerID string `json:"container"`
		NetworkID   string `json:"network"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = helper.ConnectContainerToNetwork(req.ContainerID, req.NetworkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// DisconnectContainerFromNetwork 将容器从网络断开
func (uc *DockerController) DisconnectContainerFromNetwork(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		ContainerID string `json:"container"`
		NetworkID   string `json:"network"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	forceStr := c.DefaultQuery("force", "false")
	force, err := strconv.ParseBool(forceStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid 'force' parameter"})
		return
	}

	err = helper.DisconnectContainerFromNetwork(req.ContainerID, req.NetworkID, force)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// InspectNetwork 获取网络详细信息
func (uc *DockerController) InspectNetwork(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	networkID := c.Param("id")
	networkInfo, err := helper.InspectNetwork(networkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	jsonData, err := json.Marshal(networkInfo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", jsonData)
}

// TarDirectory 将目录打包为tar包并下载
func (uc *DockerController) TarDirectory(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		Path string `json:"path"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取要打包的目录路径
	dir := req.Path
	if dir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未指定打包目录"})
		return
	}

	// 调用 TarDirectory 函数将目录打包为tar流
	tarReader, err := utils.TarDirectory(dir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("打包目录失败: %v", err)})
		return
	}
	defer tarReader.Close()

	// 设置响应头
	c.Header("Content-Type", "application/x-tar")
	c.Header("Content-Disposition", "attachment; filename=archive.tar")

	// 将tar流发送给客户端
	_, err = io.Copy(c.Writer, tarReader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("发送tar包失败: %v", err)})
		return
	}
}

// GetVolumes 获取容器的挂载信息
func (uc *DockerController) GetVolumes(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()
	
	id := c.Param("id")
	result, err := helper.GetContainerMounts(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	jsonData, err := json.Marshal(result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", jsonData)
}

// AddBindVolume 向容器添加绑定挂载
func (uc *DockerController) AddBindVolume(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		SourcePath string `json:"source"`
		TargetPath string `json:"target"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := c.Param("id")
	err = helper.AddContainerMount(id, req.SourcePath, req.TargetPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// DeleteBindVolume 从容器移除挂载绑定卷
func (uc *DockerController) DeleteBindVolume(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		TargetPath string `json:"target"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := c.Param("id")
	err = helper.RemoveContainerMount(id, req.TargetPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// CreateVolume 创建卷
func (uc *DockerController) CreateVolume(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		Name 	string 			  	`json:"name" binding:"required"`
		Driver 	string 				`json:"driver" binding:"required"`
		Options map[string]string 	`json:"options"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := helper.CreateVolume(req.Name, req.Driver, req.Options)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	jsonData, err := json.Marshal(result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", jsonData)
}

// RemoveVolume 删除卷
func (uc *DockerController) RemoveVolume(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	name := c.Param("name")
	err = helper.RemoveVolume(name, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ListVolumes 获取所有卷
func (uc *DockerController) ListVolumes(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	result, err := helper.ListVolumes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	jsonData, err := json.Marshal(result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", jsonData)
}

// InspectVolume 获取卷详情
func (uc *DockerController) InspectVolume(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	name := c.Param("name")
	result, err := helper.InspectVolume(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	jsonData, err := json.Marshal(result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", jsonData)
}

// PruneVolumes 清理未使用的卷
func (uc *DockerController) PruneVolumes(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	_, err = helper.PruneVolumes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ExportImage 将镜像导出为tar文件
func (uc *DockerController) ExportImage(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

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
	filename := strings.ReplaceAll(req.Image, ":", "-") + ".tar"
	imagePath := filepath.Join(imageDir, filename)
    
    if _, err := os.Stat(imageDir); os.IsNotExist(err) {
        if err := os.MkdirAll(imageDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建镜像保存目录失败" + err.Error()})
            return
        }
    }

	err = helper.ExportImage(req.Image, imagePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"path" : imagePath,
	})
}

// ImportImage 从tar文件导入镜像
func (uc *DockerController) ImportImage(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		Path  string `json:"path" binding:"required"`
		Image string `json:"image" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	repository, tag := helper.ParseImageReference(req.Image)
	err = helper.ImportImage(req.Path, repository, tag)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ExportContainer 将容器文件系统导出为tar文件
func (uc *DockerController) ExportContainer(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		ID   string `json:"id" binding:"required"`
		Name string `json:"name"`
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

	containerDir := filepath.Join(cfg.Data, "containers")
	filename := req.Name
	if filename == "" {
		filename = req.ID
	}
	filename = strings.ReplaceAll(filename, "/", "_") + ".tar"
	containerPath := filepath.Join(containerDir, filename)

	if _, err := os.Stat(containerDir); os.IsNotExist(err) {
		if err := os.MkdirAll(containerDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建容器导出目录失败: " + err.Error()})
			return
		}
	}

	err = helper.ExportContainer(req.ID, containerPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"path": containerPath})
}

// LoadImage 从docker save导出的tar文件加载镜像
func (uc *DockerController) LoadImage(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	var req struct {
		Path string `json:"path" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = helper.LoadImage(req.Path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

// GetConfig 获取Docker的配置信息
func (uc *DockerController) GetConfig(c *gin.Context) {
	helper, err := utils.NewDockerHelper()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("初始化Docker客户端失败: %v", err)})
		return
	}
	defer helper.Close()

	result, err := helper.GetDockerCompleteConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}