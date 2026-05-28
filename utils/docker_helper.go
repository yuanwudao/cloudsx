package utils

import (
	"archive/tar"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/registry"
	volumetypes "github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

const (
	DefaultStopTimeout = 30 * time.Second
	MaxResourceNameLen = 128
)

var (
	containerRefRegex    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.\\/:-]{0,127}$`)
	dockerNameRegex      = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	validRestartPolicies = map[string]bool{
		"no": true, "always": true, "unless-stopped": true, "on-failure": true,
	}
)

// ValidateContainerRef validates a container ID or name reference
func ValidateContainerRef(ref string) bool {
	if len(ref) == 0 {
		return false
	}
	return containerRefRegex.MatchString(ref)
}

// ValidateDockerName validates a Docker resource name
func ValidateDockerName(name string) bool {
	if len(name) == 0 || len(name) > MaxResourceNameLen {
		return false
	}
	return dockerNameRegex.MatchString(name)
}

// ValidatePath validates a filesystem path for safety
func ValidatePath(path string) error {
	cleaned := filepath.Clean(path)
	if cleaned != path {
		return fmt.Errorf("路径不规范，请使用 %s", cleaned)
	}
	if strings.Contains(path, "..") {
		return fmt.Errorf("路径不允许包含 '..'")
	}
	if !filepath.IsAbs(path) {
		return fmt.Errorf("路径必须是绝对路径")
	}
	return nil
}

// ValidateCIDR validates a CIDR subnet notation (e.g. "172.18.0.0/16", "fd00::/48")
func ValidateCIDR(cidr string) error {
	if cidr == "" {
		return nil
	}
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("CIDR 格式无效 (如 172.18.0.0/16): %v", err)
	}
	if ipNet == nil {
		return fmt.Errorf("CIDR 解析结果为空")
	}
	return nil
}

// ValidateIP validates an IP address string
func ValidateIP(addr string) error {
	if addr == "" {
		return nil
	}
	if net.ParseIP(addr) == nil {
		return fmt.Errorf("IP 地址无效: %s", addr)
	}
	return nil
}

// SanitizeFilename sanitizes a string for use as a filename
func SanitizeFilename(name string) string {
	r := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "-",
		"..", "_",
		"\x00", "",
	)
	return r.Replace(name)
}

// ValidatePortMapping validates a port mapping string (format: port or port/protocol)
func ValidatePortMapping(port string) bool {
	parts := strings.Split(port, "/")
	if len(parts) == 0 || len(parts) > 2 {
		return false
	}
	num, err := strconv.Atoi(parts[0])
	if err != nil || num < 1 || num > 65535 {
		return false
	}
	if len(parts) == 2 {
		proto := strings.ToLower(parts[1])
		if proto != "tcp" && proto != "udp" && proto != "sctp" {
			return false
		}
	}
	return true
}

// DockerHelper Docker操作工具结构体
type DockerHelper struct {
	client *client.Client
}

// NewDockerHelper 创建Docker操作实例
func NewDockerHelper() (*DockerHelper, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("初始化Docker客户端失败: %w", err)
	}
	return &DockerHelper{
		client: cli,
	}, nil
}

// Close 关闭客户端连接
func (d *DockerHelper) Close() error {
	return d.client.Close()
}

// Ping 检测Docker连接是否可用
func (d *DockerHelper) Ping() error {
	_, err := d.client.Ping(context.Background())
	return err
}

// ------------------------------ 容器操作 ------------------------------

// ContainerInfo 容器信息结构体
type ContainerInfo struct {
	ID        string
	Name      string
	Image     string
	Status    string
	IPAddress string
	Ports     []string
	Created   string
	Command   string
	Networks  map[string]string
	Running   bool
}

// ContainerCreateOptions 容器创建选项
type ContainerCreateOptions struct {
	Env               []string
	PortMappings      map[string]string
	Mounts            map[string]string
	Networks          []string
	RestartPolicy     string
	RestartRetryCount int
	MemoryLimit       int64
	CPULimit          float64
}

// CreateContainer 创建并启动容器
func (d *DockerHelper) CreateContainer(
	image string,
	name string,
	opts ContainerCreateOptions,
) (string, error) {
	portBindings := nat.PortMap{}
	exposedPorts := nat.PortSet{}
	for containerPort, hostPort := range opts.PortMappings {
		port := nat.Port(containerPort)
		exposedPorts[port] = struct{}{}
		portBindings[port] = []nat.PortBinding{
			{HostPort: hostPort},
		}
	}

	mountPoints := []mount.Mount{}
	for hostPath, containerPath := range opts.Mounts {
		absHostPath, err := filepath.Abs(hostPath)
		if err != nil {
			return "", fmt.Errorf("解析主机路径失败: %w", err)
		}
		mountPoints = append(mountPoints, mount.Mount{
			Type:   mount.TypeBind,
			Source: absHostPath,
			Target: containerPath,
		})
	}

	networkingConfig := &network.NetworkingConfig{
		EndpointsConfig: make(map[string]*network.EndpointSettings),
	}
	for _, networkName := range opts.Networks {
		networkingConfig.EndpointsConfig[networkName] = &network.EndpointSettings{}
	}

	restartPolicy := opts.RestartPolicy
	if restartPolicy == "" {
		restartPolicy = "no"
	}
	if !validRestartPolicies[restartPolicy] {
		return "", fmt.Errorf("无效的重启策略: %s (可选: no, always, unless-stopped, on-failure)", restartPolicy)
	}

	hostConfig := &container.HostConfig{
		PortBindings: portBindings,
		Mounts:       mountPoints,
		RestartPolicy: container.RestartPolicy{
			Name:              restartPolicy,
			MaximumRetryCount: opts.RestartRetryCount,
		},
	}

	if opts.MemoryLimit > 0 {
		hostConfig.Resources.Memory = opts.MemoryLimit
	}
	if opts.CPULimit > 0 {
		hostConfig.Resources.NanoCPUs = int64(opts.CPULimit * 1e9)
	}

	resp, err := d.client.ContainerCreate(context.Background(), &container.Config{
		Image:        image,
		Env:          opts.Env,
		ExposedPorts: exposedPorts,
	}, hostConfig, networkingConfig, nil, name)
	if err != nil {
		return "", fmt.Errorf("创建容器失败: %w", err)
	}

	if err := d.client.ContainerStart(context.Background(), resp.ID, types.ContainerStartOptions{}); err != nil {
		d.client.ContainerRemove(context.Background(), resp.ID, types.ContainerRemoveOptions{})
		return "", fmt.Errorf("启动容器失败: %w", err)
	}

	return resp.ID, nil
}

// StartContainer 启动已停止的容器
func (d *DockerHelper) StartContainer(containerID string) error {
	err := d.client.ContainerStart(context.Background(), containerID, types.ContainerStartOptions{})
	if err != nil && strings.Contains(err.Error(), "iptables") && strings.Contains(err.Error(), "No chain/target/match by that name") {
		if fixErr := fixDockerIPTables(); fixErr != nil {
			return fmt.Errorf("启动容器失败且自动修复iptables失败: %w, 修复错误: %v", err, fixErr)
		}
		newClient, clientErr := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
		if clientErr != nil {
			return fmt.Errorf("iptables已修复但重建Docker客户端失败: %w", clientErr)
		}
		d.client = newClient
		err = d.client.ContainerStart(context.Background(), containerID, types.ContainerStartOptions{})
	}
	return err
}

func fixDockerIPTables() error {
	// 尝试创建缺失的 iptables 链
	for _, args := range [][]string{
		{"-t", "nat", "-N", "DOCKER"},
		{"-t", "filter", "-N", "DOCKER"},
	} {
		cmd := exec.Command("iptables", args...)
		_ = cmd.Run() // 忽略错误，链可能已存在
	}

	// 重启 Docker 服务以恢复完整的 iptables 规则
	cmd := exec.Command("systemctl", "restart", "docker")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("重启Docker失败: %s, %v", string(output), err)
	}

	// 等待 Docker 服务就绪
	for i := 0; i < 30; i++ {
		time.Sleep(time.Second)
		checkCmd := exec.Command("systemctl", "is-active", "docker")
		output, _ := checkCmd.Output()
		if strings.TrimSpace(string(output)) == "active" {
			// 额外等待 Docker daemon 完全初始化
			time.Sleep(2 * time.Second)
			return nil
		}
	}
	return fmt.Errorf("Docker服务重启后未就绪")
}

// RenameContainer 重命名容器
func (d *DockerHelper) RenameContainer(containerID, newName string) error {
	return d.client.ContainerRename(context.Background(), containerID, newName)
}

// PauseContainer 暂停容器
func (d *DockerHelper) PauseContainer(containerID string) error {
	return d.client.ContainerPause(context.Background(), containerID)
}

// UnpauseContainer 恢复容器
func (d *DockerHelper) UnpauseContainer(containerID string) error {
	return d.client.ContainerUnpause(context.Background(), containerID)
}

// PruneContainers 清理已停止的容器
func (d *DockerHelper) PruneContainers() (types.ContainersPruneReport, error) {
	report, err := d.client.ContainersPrune(context.Background(), filters.NewArgs())
	if err != nil {
		return types.ContainersPruneReport{}, fmt.Errorf("清理容器失败: %w", err)
	}
	return report, nil
}

// ContainerStats 获取容器资源使用统计
func (d *DockerHelper) ContainerStats(containerID string) (types.ContainerStats, error) {
	stats, err := d.client.ContainerStats(context.Background(), containerID, false)
	if err != nil {
		return types.ContainerStats{}, fmt.Errorf("获取容器统计失败: %w", err)
	}
	return stats, nil
}

// ListContainers 列出容器
func (d *DockerHelper) ListContainers(all bool) ([]ContainerInfo, error) {
	containers, err := d.client.ContainerList(context.Background(), types.ContainerListOptions{
		All: all,
	})
	if err != nil {
		return nil, fmt.Errorf("获取容器列表失败: %w", err)
	}

	result := []ContainerInfo{}
	for _, c := range containers {
		networks := make(map[string]string)
		for name, netConfig := range c.NetworkSettings.Networks {
			if netConfig.IPAddress != "" {
				networks[name] = netConfig.IPAddress
			}
		}

		ipAddress := ""
		if len(networks) > 0 {
			if ip, ok := networks["bridge"]; ok {
				ipAddress = ip
			} else {
				for _, ip := range networks {
					ipAddress = ip
					break
				}
			}
		}

		ports := []string{}
		for _, p := range c.Ports {
			if p.PublicPort > 0 {
				ports = append(ports, fmt.Sprintf("%d->%d/%s", p.PublicPort, p.PrivatePort, p.Type))
			}
		}

		name := ""
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}

		result = append(result, ContainerInfo{
			ID:        c.ID[:12],
			Name:      name,
			Image:     c.Image,
			Status:    c.Status,
			IPAddress: ipAddress,
			Ports:     ports,
			Created:   time.Unix(c.Created, 0).Format("2006-01-02 15:04:05"),
			Command:   c.Command,
			Networks:  networks,
			Running:   c.State == "running",
		})
	}

	return result, nil
}

// InspectContainer 获取容器详细信息
func (d *DockerHelper) InspectContainer(containerID string) (types.ContainerJSON, error) {
	return d.client.ContainerInspect(context.Background(), containerID)
}

// ContainerLogsOptions 容器日志选项
type ContainerLogsOptions struct {
	Tail       string
	Follow     bool
	Since      string
	Until      string
	Timestamps bool
}

// ContainerLogs 获取容器日志
func (d *DockerHelper) ContainerLogs(containerID string, opts ContainerLogsOptions) (io.ReadCloser, error) {
	return d.client.ContainerLogs(context.Background(), containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       opts.Tail,
		Follow:     opts.Follow,
		Since:      opts.Since,
		Until:      opts.Until,
		Timestamps: opts.Timestamps,
	})
}

// StopContainer 停止容器
func (d *DockerHelper) StopContainer(containerID string, timeout *time.Duration) error {
	return d.client.ContainerStop(context.Background(), containerID, timeout)
}

// RemoveContainer 删除容器
func (d *DockerHelper) RemoveContainer(containerID string, force bool) error {
	return d.client.ContainerRemove(context.Background(), containerID, types.ContainerRemoveOptions{
		Force: force,
	})
}

// RestartContainer 重启容器
func (d *DockerHelper) RestartContainer(containerID string, timeout *time.Duration) error {
	return d.client.ContainerRestart(context.Background(), containerID, timeout)
}

// ------------------------------ 镜像操作 ------------------------------

// ImageInfo 镜像信息结构体
type ImageInfo struct {
	ID          string
	RepoTags    []string
	Created     string
	Size        int64
	VirtualSize int64
}

// PullImage 拉取镜像，返回响应流供调用者读取进度
func (d *DockerHelper) PullImage(image string) (io.ReadCloser, error) {
	resp, err := d.client.ImagePull(context.Background(), image, types.ImagePullOptions{})
	if err != nil {
		return nil, fmt.Errorf("拉取镜像失败: %w", err)
	}
	return resp, nil
}

// ListImages 列出镜像
func (d *DockerHelper) ListImages(all bool) ([]ImageInfo, error) {
	images, err := d.client.ImageList(context.Background(), types.ImageListOptions{
		All: all,
	})
	if err != nil {
		return nil, fmt.Errorf("获取镜像列表失败: %w", err)
	}

	result := []ImageInfo{}
	for _, img := range images {
		id := strings.TrimPrefix(img.ID, "sha256:")
		if len(id) > 12 {
			id = id[:12]
		}
		result = append(result, ImageInfo{
			ID:          id,
			RepoTags:    img.RepoTags,
			Created:     time.Unix(img.Created, 0).Format("2006-01-02 15:04:05"),
			Size:        img.Size,
			VirtualSize: img.VirtualSize,
		})
	}

	return result, nil
}

// RemoveImage 删除镜像
func (d *DockerHelper) RemoveImage(imageID string, force bool) error {
	_, err := d.client.ImageRemove(context.Background(), imageID, types.ImageRemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
	return err
}

// BuildImage 构建镜像，返回构建输出流供调用者读取进度
func (d *DockerHelper) BuildImage(contextDir, tag, dockerfile string) (io.ReadCloser, error) {
	tarReader, err := TarDirectory(contextDir)
	if err != nil {
		return nil, fmt.Errorf("打包构建目录失败: %w", err)
	}

	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}

	buildResp, err := d.client.ImageBuild(context.Background(), tarReader, types.ImageBuildOptions{
		Tags:        []string{tag},
		Dockerfile:  dockerfile,
		Remove:      true,
		ForceRemove: true,
	})
	if err != nil {
		tarReader.Close()
		return nil, fmt.Errorf("构建镜像失败: %w", err)
	}

	return &buildReadCloser{body: buildResp.Body, tar: tarReader}, nil
}

// buildReadCloser 包装构建输出流，关闭时同时关闭 tar 流
type buildReadCloser struct {
	body io.ReadCloser
	tar  io.ReadCloser
}

func (b *buildReadCloser) Read(p []byte) (int, error) {
	return b.body.Read(p)
}

func (b *buildReadCloser) Close() error {
	err := b.body.Close()
	b.tar.Close()
	return err
}

// TagImage 为镜像添加标签
func (d *DockerHelper) TagImage(imageRef, newTag string) error {
	return d.client.ImageTag(context.Background(), imageRef, newTag)
}

// SearchImages 搜索镜像
func (d *DockerHelper) SearchImages(term string) ([]registry.SearchResult, error) {
	results, err := d.client.ImageSearch(context.Background(), term, types.ImageSearchOptions{Limit: 100})
	if err != nil {
		return nil, fmt.Errorf("搜索镜像失败: %w", err)
	}
	return results, nil
}

// PruneImages 清理悬空镜像
func (d *DockerHelper) PruneImages() (types.ImagesPruneReport, error) {
	report, err := d.client.ImagesPrune(context.Background(), filters.NewArgs())
	if err != nil {
		return types.ImagesPruneReport{}, fmt.Errorf("清理镜像失败: %w", err)
	}
	return report, nil
}

// ExportContainer 将容器文件系统导出为 tar 文件
func (d *DockerHelper) ExportContainer(containerID string, outputPath string) error {
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	content, err := d.client.ContainerExport(context.Background(), containerID)
	if err != nil {
		return fmt.Errorf("导出容器失败: %w", err)
	}
	defer content.Close()

	_, err = io.Copy(outFile, content)
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// LoadImage 从 docker save 导出的 tar 文件加载镜像
func (d *DockerHelper) LoadImage(tarPath string) error {
	tarFile, err := os.Open(tarPath)
	if err != nil {
		return fmt.Errorf("打开 tar 文件失败: %w", err)
	}
	defer tarFile.Close()

	resp, err := d.client.ImageLoad(context.Background(), tarFile, false)
	if err != nil {
		return fmt.Errorf("加载镜像失败: %w", err)
	}
	defer resp.Body.Close()

	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// ------------------------------ 网络操作 ------------------------------

// NetworkInfo 网络信息结构体
type NetworkInfo struct {
	ID          string
	Name        string
	Driver      string
	Scope       string
	IPAMSubnet  string
	IPAMGateway string
	Created     string
}

// CreateNetwork 创建网络
func (d *DockerHelper) CreateNetwork(name, driver, subnet, gateway string) (string, error) {
	ipamConfig := &network.IPAM{}

	if subnet != "" {
		ipamConfig = &network.IPAM{
			Config: []network.IPAMConfig{
				{
					Subnet:  subnet,
					Gateway: gateway,
				},
			},
		}
	}

	resp, err := d.client.NetworkCreate(context.Background(), name, types.NetworkCreate{
		Driver: driver,
		IPAM:   ipamConfig,
	})
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// ListNetworks 列出网络
func (d *DockerHelper) ListNetworks() ([]NetworkInfo, error) {
	networks, err := d.client.NetworkList(context.Background(), types.NetworkListOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取网络列表失败: %w", err)
	}

	result := []NetworkInfo{}
	for _, net := range networks {
		ipamSubnet := ""
		ipamGateway := ""

		if len(net.IPAM.Config) > 0 {
			ipamSubnet = net.IPAM.Config[0].Subnet
			ipamGateway = net.IPAM.Config[0].Gateway
		}

		result = append(result, NetworkInfo{
			ID:          net.ID[:12],
			Name:        net.Name,
			Driver:      net.Driver,
			Scope:       net.Scope,
			IPAMSubnet:  ipamSubnet,
			IPAMGateway: ipamGateway,
			Created:     net.Created.Format("2006-01-02 15:04:05"),
		})
	}

	return result, nil
}

// RemoveNetwork 删除网络
func (d *DockerHelper) RemoveNetwork(networkID string) error {
	return d.client.NetworkRemove(context.Background(), networkID)
}

// ConnectContainerToNetwork 将容器连接到网络
func (d *DockerHelper) ConnectContainerToNetwork(containerID, networkID string) error {
	return d.client.NetworkConnect(context.Background(), networkID, containerID, nil)
}

// DisconnectContainerFromNetwork 将容器从网络断开
func (d *DockerHelper) DisconnectContainerFromNetwork(containerID, networkID string, force bool) error {
	return d.client.NetworkDisconnect(context.Background(), networkID, containerID, force)
}

// InspectNetwork 获取网络详细信息
func (d *DockerHelper) InspectNetwork(networkID string) (types.NetworkResource, error) {
	return d.client.NetworkInspect(context.Background(), networkID, types.NetworkInspectOptions{})
}

// ------------------------------ 辅助函数 ------------------------------

// TarDirectory 将目录打包为tar流（用于镜像构建）
func TarDirectory(dir string) (io.ReadCloser, error) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, fmt.Errorf("目录不存在: %s", dir)
	}

	reader, writer := io.Pipe()
	tarWriter := tar.NewWriter(writer)

	go func() {
		var walkErr error
		defer func() {
			if walkErr != nil {
				writer.CloseWithError(walkErr)
			} else {
				tarWriter.Close()
				writer.Close()
			}
		}()

		walkErr = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			base := filepath.Base(path)
			if strings.HasPrefix(base, ".") && base != ".dockerignore" {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			header, err := tar.FileInfoHeader(info, info.Name())
			if err != nil {
				return err
			}

			relPath, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			header.Name = filepath.ToSlash(relPath)

			if err := tarWriter.WriteHeader(header); err != nil {
				return err
			}

			if !info.IsDir() {
				file, err := os.Open(path)
				if err != nil {
					return err
				}
				_, copyErr := io.Copy(tarWriter, file)
				file.Close()
				return copyErr
			}
			return nil
		})
	}()

	return reader, nil
}

// ExportImage 将镜像导出为 tar 文件
func (d *DockerHelper) ExportImage(imageRef string, outputPath string) error {
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	imageTar, err := d.client.ImageSave(context.Background(), []string{imageRef})
	if err != nil {
		return fmt.Errorf("导出镜像失败: %w", err)
	}
	defer imageTar.Close()

	_, err = io.Copy(outFile, imageTar)
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// ImportImage 从 tar 文件导入镜像
func (d *DockerHelper) ImportImage(tarPath string, reference string, tag string) error {
	tarFile, err := os.Open(tarPath)
	if err != nil {
		return fmt.Errorf("打开 tar 文件失败: %w", err)
	}
	defer tarFile.Close()

	importOptions := types.ImageImportOptions{
		Tag: tag,
	}

	response, err := d.client.ImageImport(context.Background(), types.ImageImportSource{
		Source:     tarFile,
		SourceName: "-",
	}, reference, importOptions)
	if err != nil {
		return fmt.Errorf("导入镜像失败: %w", err)
	}
	defer response.Close()

	_, err = io.Copy(io.Discard, response)
	if err != nil {
		return fmt.Errorf("读取导入响应失败: %w", err)
	}

	return nil
}

// ParseImageReference 解析镜像引用为仓库名和标签
func (d *DockerHelper) ParseImageReference(ref string) (string, string) {
	lastColon := strings.LastIndex(ref, ":")
	if lastColon < 0 {
		return ref, "latest"
	}

	afterColon := ref[lastColon+1:]
	if strings.Contains(afterColon, "/") {
		return ref, "latest"
	}

	return ref[:lastColon], afterColon
}

// ------------------------------ 挂载管理操作 ------------------------------

// GetContainerMounts 获取容器的挂载信息
func (d *DockerHelper) GetContainerMounts(containerID string) ([]mount.Mount, error) {
	inspect, err := d.client.ContainerInspect(context.Background(), containerID)
	if err != nil {
		return nil, fmt.Errorf("获取容器信息失败: %w", err)
	}

	var mounts []mount.Mount
	for _, mp := range inspect.Mounts {
		m := mount.Mount{
			Type:     mount.Type(mp.Type),
			Source:   mp.Source,
			Target:   mp.Destination,
			ReadOnly: !mp.RW,
		}
		mounts = append(mounts, m)
	}
	return mounts, nil
}

// deepCopyEndpoint 通过 JSON 序列化/反序列化实现网络端点配置的深拷贝
func deepCopyEndpoint(ep *network.EndpointSettings) *network.EndpointSettings {
	if ep == nil {
		return nil
	}
	data, err := json.Marshal(ep)
	if err != nil {
		fallback := *ep
		return &fallback
	}
	var copy network.EndpointSettings
	if err := json.Unmarshal(data, &copy); err != nil {
		fallback := *ep
		return &fallback
	}
	return &copy
}

// recreateContainer recreates a container with modified mount configuration.
// Saves original configuration and attempts rollback on failure.
func (d *DockerHelper) recreateContainer(containerID string, modifyMounts func([]mount.Mount) []mount.Mount) error {
	inspect, err := d.client.ContainerInspect(context.Background(), containerID)
	if err != nil {
		return fmt.Errorf("获取容器信息失败: %w", err)
	}

	wasRunning := inspect.State.Running

	// 在停止前深拷贝网络配置（部分驱动在停止后会断开连接）
	savedNetworks := make(map[string]*network.EndpointSettings, len(inspect.NetworkSettings.Networks))
	for name, ep := range inspect.NetworkSettings.Networks {
		savedNetworks[name] = deepCopyEndpoint(ep)
	}

	if wasRunning {
		timeout := DefaultStopTimeout
		if err := d.StopContainer(containerID, &timeout); err != nil {
			return fmt.Errorf("停止容器失败: %w", err)
		}
		inspect, err = d.client.ContainerInspect(context.Background(), containerID)
		if err != nil {
			return fmt.Errorf("获取容器信息失败: %w", err)
		}
	}

	originalName := strings.TrimPrefix(inspect.Name, "/")
	if originalName == "" {
		return fmt.Errorf("无法获取原容器名称")
	}

	originalMounts := inspect.HostConfig.Mounts
	newMounts := modifyMounts(originalMounts)
	if newMounts == nil {
		return nil
	}
	inspect.HostConfig.Mounts = newMounts

	containerConfig := &container.Config{
		Hostname:         inspect.Config.Hostname,
		Domainname:       inspect.Config.Domainname,
		User:             inspect.Config.User,
		AttachStdin:      inspect.Config.AttachStdin,
		AttachStdout:     inspect.Config.AttachStdout,
		AttachStderr:     inspect.Config.AttachStderr,
		ExposedPorts:     inspect.Config.ExposedPorts,
		Tty:              inspect.Config.Tty,
		OpenStdin:        inspect.Config.OpenStdin,
		StdinOnce:        inspect.Config.StdinOnce,
		Env:              inspect.Config.Env,
		Cmd:              inspect.Config.Cmd,
		Healthcheck:      inspect.Config.Healthcheck,
		ArgsEscaped:      inspect.Config.ArgsEscaped,
		Image:            inspect.Config.Image,
		Volumes:          inspect.Config.Volumes,
		WorkingDir:       inspect.Config.WorkingDir,
		Entrypoint:       inspect.Config.Entrypoint,
		NetworkDisabled:  inspect.Config.NetworkDisabled,
		MacAddress:       inspect.Config.MacAddress,
		OnBuild:          inspect.Config.OnBuild,
		Labels:           inspect.Config.Labels,
		StopSignal:       inspect.Config.StopSignal,
		StopTimeout:      inspect.Config.StopTimeout,
		Shell:            inspect.Config.Shell,
	}

	networkingConfig := &network.NetworkingConfig{
		EndpointsConfig: savedNetworks,
	}

	// 先重命名旧容器而非直接删除，防止新容器创建失败时丢失旧容器
	backupName := originalName + "_cloudsx_backup"
	if err := d.client.ContainerRename(context.Background(), containerID, backupName); err != nil {
		return fmt.Errorf("重命名旧容器失败: %w", err)
	}

	createResp, err := d.client.ContainerCreate(
		context.Background(),
		containerConfig,
		inspect.HostConfig,
		networkingConfig,
		nil,
		originalName,
	)
	if err != nil {
		// 回滚：将旧容器改名回来
		d.client.ContainerRename(context.Background(), containerID, originalName)
		return fmt.Errorf("创建新容器失败: %w", err)
	}

	if wasRunning {
		if err := d.client.ContainerStart(context.Background(), createResp.ID, types.ContainerStartOptions{}); err != nil {
			// 新容器启动失败，清理新容器并恢复旧容器
			d.client.ContainerRemove(context.Background(), createResp.ID, types.ContainerRemoveOptions{Force: true})
			d.client.ContainerRename(context.Background(), containerID, originalName)
			if startErr := d.client.ContainerStart(context.Background(), containerID, types.ContainerStartOptions{}); startErr != nil {
				fmt.Printf("警告: 恢复旧容器启动失败 (%s): %v\n", originalName, startErr)
			}
			return fmt.Errorf("启动新容器失败: %w", err)
		}
	}

	// 新容器创建并启动成功，安全删除旧容器
	d.client.ContainerRemove(context.Background(), containerID, types.ContainerRemoveOptions{})

	return nil
}

// AddContainerMount 向容器添加挂载（已有同路径则跳过）
func (d *DockerHelper) AddContainerMount(containerID, hostPath, containerPath string) error {
	absHostPath, err := filepath.Abs(hostPath)
	if err != nil {
		return fmt.Errorf("解析主机路径失败: %w", err)
	}

	return d.recreateContainer(containerID, func(mounts []mount.Mount) []mount.Mount {
		for _, m := range mounts {
			if m.Target == containerPath {
				return nil
			}
		}
		return append(mounts, mount.Mount{
			Type:   mount.TypeBind,
			Source: absHostPath,
			Target: containerPath,
		})
	})
}

// RemoveContainerMount 从容器移除挂载（挂载不存在时跳过）
func (d *DockerHelper) RemoveContainerMount(containerID, containerPath string) error {
	return d.recreateContainer(containerID, func(mounts []mount.Mount) []mount.Mount {
		found := false
		filtered := make([]mount.Mount, 0, len(mounts))
		for _, m := range mounts {
			if m.Target == containerPath {
				found = true
				continue
			}
			filtered = append(filtered, m)
		}
		if !found {
			return nil
		}
		return filtered
	})
}

// CreateVolume 创建 Docker 卷
func (d *DockerHelper) CreateVolume(name string, driver string, opts map[string]string) (types.Volume, error) {
	options := volumetypes.VolumeCreateBody{
		Name:       name,
		Driver:     driver,
		DriverOpts: opts,
	}

	volume, err := d.client.VolumeCreate(context.Background(), options)
	if err != nil {
		return types.Volume{}, fmt.Errorf("创建卷失败: %w", err)
	}
	return volume, nil
}

// RemoveVolume 删除 Docker 卷
func (d *DockerHelper) RemoveVolume(name string, force bool) error {
	err := d.client.VolumeRemove(context.Background(), name, force)
	if err != nil {
		return fmt.Errorf("删除卷失败: %w", err)
	}
	return nil
}

// ListVolumes 获取所有 Docker 卷
func (d *DockerHelper) ListVolumes() ([]types.Volume, error) {
	filter := filters.NewArgs()

	result, err := d.client.VolumeList(context.Background(), filter)
	if err != nil {
		return nil, fmt.Errorf("获取卷列表失败: %w", err)
	}

	volumes := make([]types.Volume, len(result.Volumes))
	for i, volPtr := range result.Volumes {
		if volPtr != nil {
			volumes[i] = *volPtr
		}
	}

	return volumes, nil
}

// InspectVolume 获取卷详情
func (d *DockerHelper) InspectVolume(name string) (types.Volume, error) {
	volume, err := d.client.VolumeInspect(context.Background(), name)
	if err != nil {
		return types.Volume{}, fmt.Errorf("获取卷详情失败: %w", err)
	}
	return volume, nil
}

// PruneVolumes 清理未使用的卷
func (d *DockerHelper) PruneVolumes() (types.VolumesPruneReport, error) {
	filter := filters.NewArgs()
	report, err := d.client.VolumesPrune(context.Background(), filter)
	if err != nil {
		return types.VolumesPruneReport{}, fmt.Errorf("清理卷失败: %w", err)
	}
	return report, nil
}

// ------------------------------ 容器扩展操作 ------------------------------

// ExecCreateOptions 容器执行命令选项
type ExecCreateOptions struct {
	Cmd          []string
	Env          []string
	User         string
	WorkingDir   string
	Detach       bool
	Tty          bool
	AttachStdout bool
	AttachStderr bool
}

// ExecCreate 在容器内创建一个执行实例
func (d *DockerHelper) ExecCreate(containerID string, opts ExecCreateOptions) (string, error) {
	resp, err := d.client.ContainerExecCreate(context.Background(), containerID, types.ExecConfig{
		Cmd:          opts.Cmd,
		Env:          opts.Env,
		User:         opts.User,
		WorkingDir:   opts.WorkingDir,
		Detach:       opts.Detach,
		Tty:          true,
		AttachStdout: opts.AttachStdout,
		AttachStderr: opts.AttachStderr,
		AttachStdin:  false,
	})
	if err != nil {
		return "", fmt.Errorf("创建执行实例失败: %w", err)
	}
	return resp.ID, nil
}

// ExecStart 开始执行已创建的执行实例，返回原始输出流（Tty 模式避免多路复用头）
func (d *DockerHelper) ExecStart(execID string) (types.HijackedResponse, error) {
	conn, err := d.client.ContainerExecAttach(context.Background(), execID, types.ExecStartCheck{
		Detach: false,
		Tty:    true,
	})
	if err != nil {
		return types.HijackedResponse{}, fmt.Errorf("执行命令失败: %w", err)
	}
	return conn, nil
}

// ExecInspect 检查执行实例的状态
func (d *DockerHelper) ExecInspect(execID string) (types.ContainerExecInspect, error) {
	return d.client.ContainerExecInspect(context.Background(), execID)
}

// CommitContainer 将容器更改提交为新镜像
func (d *DockerHelper) CommitContainer(containerID, repository, tag, comment, author string, changes []string) (string, error) {
	ref := repository
	if tag != "" {
		ref = repository + ":" + tag
	}
	resp, err := d.client.ContainerCommit(context.Background(), containerID, types.ContainerCommitOptions{
		Reference: ref,
		Comment:   comment,
		Author:    author,
		Changes:   changes,
	})
	if err != nil {
		return "", fmt.Errorf("提交容器失败: %w", err)
	}
	return resp.ID, nil
}

// TopContainer 获取容器内的进程列表
func (d *DockerHelper) TopContainer(containerID string, psArgs string) (container.ContainerTopOKBody, error) {
	args := []string{}
	if psArgs != "" {
		for _, arg := range strings.Fields(psArgs) {
			if !isSafePsArg(arg) {
				return container.ContainerTopOKBody{}, fmt.Errorf("不安全的 ps 参数: %s", arg)
			}
			args = append(args, arg)
		}
	}
	result, err := d.client.ContainerTop(context.Background(), containerID, args)
	if err != nil {
		return container.ContainerTopOKBody{}, fmt.Errorf("获取容器进程失败: %w", err)
	}
	return result, nil
}

// isSafePsArg 校验 ps 命令参数只允许安全字符
func isSafePsArg(arg string) bool {
	if len(arg) > 20 {
		return false
	}
	safe, _ := regexp.MatchString(`^[a-zA-Z0-9_-]+$`, arg)
	return safe
}

// CopyFromContainer 从容器内复制文件到主机（自动解压 tar 提取实际文件内容）
func (d *DockerHelper) CopyFromContainer(containerID, srcPath, dstHostPath string) (types.ContainerPathStat, error) {
	reader, stat, err := d.client.CopyFromContainer(context.Background(), containerID, srcPath)
	if err != nil {
		return types.ContainerPathStat{}, fmt.Errorf("从容器复制文件失败: %w", err)
	}
	defer reader.Close()

	if !stat.Mode.IsRegular() {
		return stat, fmt.Errorf("不支持复制非普通文件（目录/设备等），请指定具体文件路径")
	}

	tr := tar.NewReader(reader)
	_, err = tr.Next()
	if err != nil {
		return stat, fmt.Errorf("读取容器 tar 流失败: %w", err)
	}

	outFile, err := os.Create(dstHostPath)
	if err != nil {
		return stat, fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, tr)
	if err != nil {
		return stat, fmt.Errorf("写入文件失败: %w", err)
	}

	return stat, nil
}

// CopyToContainer 将主机文件复制到容器内
func (d *DockerHelper) CopyToContainer(containerID, srcHostPath, dstContainerPath string) error {
	srcFile, err := os.Open(srcHostPath)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %w", err)
	}
	defer srcFile.Close()

	// Docker API 需要 tar 格式的输入流
	pipeReader, pipeWriter := io.Pipe()
	tarWriter := tar.NewWriter(pipeWriter)

	go func() {
		defer tarWriter.Close()
		defer pipeWriter.Close()

		info, err := srcFile.Stat()
		if err != nil {
			pipeWriter.CloseWithError(err)
			return
		}

		header, err := tar.FileInfoHeader(info, filepath.Base(srcHostPath))
		if err != nil {
			pipeWriter.CloseWithError(err)
			return
		}
		header.Name = filepath.Base(dstContainerPath)

		if err := tarWriter.WriteHeader(header); err != nil {
			pipeWriter.CloseWithError(err)
			return
		}

		if _, err := io.Copy(tarWriter, srcFile); err != nil {
			pipeWriter.CloseWithError(err)
		}
	}()

	err = d.client.CopyToContainer(context.Background(), containerID, filepath.Dir(dstContainerPath), pipeReader, types.CopyToContainerOptions{})
	if err != nil {
		return fmt.Errorf("复制文件到容器失败: %w", err)
	}

	return nil
}

// ImageHistory 获取镜像的构建历史
func (d *DockerHelper) ImageHistory(imageID string) ([]image.HistoryResponseItem, error) {
	history, err := d.client.ImageHistory(context.Background(), imageID)
	if err != nil {
		return nil, fmt.Errorf("获取镜像历史失败: %w", err)
	}
	return history, nil
}

// PullImageWithAuth 拉取镜像（支持私有仓库认证）
func (d *DockerHelper) PullImageWithAuth(imageRef, username, password string) (io.ReadCloser, error) {
	options := types.ImagePullOptions{}
	if username != "" {
		auth := types.AuthConfig{
			Username: username,
			Password: password,
		}
		authBytes, err := json.Marshal(auth)
		if err != nil {
			return nil, fmt.Errorf("编码认证信息失败: %w", err)
		}
		options.RegistryAuth = string(authBytes)
	}

	resp, err := d.client.ImagePull(context.Background(), imageRef, options)
	if err != nil {
		return nil, fmt.Errorf("拉取镜像失败: %w", err)
	}
	return resp, nil
}

// UpdateContainerResources 热更新容器资源限制
func (d *DockerHelper) UpdateContainerResources(containerID string, memoryLimit int64, cpuLimit float64) error {
	if memoryLimit <= 0 && cpuLimit <= 0 {
		return fmt.Errorf("至少需要指定一项资源限制（memoryLimit 或 cpuLimit）")
	}

	updateConfig := container.UpdateConfig{}
	if memoryLimit > 0 {
		updateConfig.Memory = memoryLimit
	}
	if cpuLimit > 0 {
		updateConfig.NanoCPUs = int64(cpuLimit * 1e9)
	}

	_, err := d.client.ContainerUpdate(context.Background(), containerID, updateConfig)
	if err != nil {
		return fmt.Errorf("更新容器资源失败: %w", err)
	}
	return nil
}

// WaitContainer 等待容器停止，返回退出码。使用 caller 传入的 ctx 控制超时。
func (d *DockerHelper) WaitContainer(ctx context.Context, containerID string) (int, error) {
	resultC, errC := d.client.ContainerWait(ctx, containerID, container.WaitConditionNotRunning)
	select {
	case result := <-resultC:
		return int(result.StatusCode), nil
	case err := <-errC:
		return -1, fmt.Errorf("等待容器失败: %w", err)
	case <-ctx.Done():
		return -1, fmt.Errorf("等待容器超时: %w", ctx.Err())
	}
}

// DockerEvents 获取 Docker 事件流
func (d *DockerHelper) DockerEvents(ctx context.Context, since, until string) (<-chan events.Message, <-chan error) {
	options := types.EventsOptions{
		Since: since,
		Until: until,
	}
	return d.client.Events(ctx, options)
}

// DiskUsage 获取 Docker 磁盘使用情况
func (d *DockerHelper) DiskUsage() (types.DiskUsage, error) {
	usage, err := d.client.DiskUsage(context.Background())
	if err != nil {
		return types.DiskUsage{}, fmt.Errorf("获取磁盘使用情况失败: %w", err)
	}
	return usage, nil
}

// ------------------------------ 配置信息 ------------------------------

// DockerRegistryConfig 镜像仓库相关配置
type DockerRegistryConfig struct {
	RegistryMirrors    []string               `json:"registry-mirrors"`
	InsecureRegistries []string               `json:"insecure-registries"`
	RegistryConfig     map[string]interface{} `json:"registry-config"`
	AllowedRegistries  []string               `json:"allowed-registries"`
	BlockedRegistries  []string               `json:"blocked-registries"`
}

// DockerNetworkConfig 网络相关配置
type DockerNetworkConfig struct {
	Bridge         string   `json:"bridge"`
	DefaultNetwork string   `json:"default-network"`
	Networks       []string `json:"networks"`
}

// DockerStorageConfig 存储相关配置
type DockerStorageConfig struct {
	Driver          string            `json:"driver"`
	DriverStatus    [][2]string       `json:"driver-status"`
	RootDir         string            `json:"root-dir"`
	GraphDriverInfo map[string]string `json:"graph-driver-info"`
}

// DockerCompleteConfig 完整的Docker配置信息
type DockerCompleteConfig struct {
	GeneralInfo    types.Info            `json:"general-info"`
	SocketPath     string                `json:"socket-path"`
	ConfigFilePath string                `json:"config-file-path"`
	RegistryConfig DockerRegistryConfig  `json:"registry-config"`
	NetworkConfig  DockerNetworkConfig   `json:"network-config"`
	StorageConfig  DockerStorageConfig   `json:"storage-config"`
	DebugMode      bool                  `json:"debug-mode"`
	LogLevel       string                `json:"log-level"`
	Experimental   bool                  `json:"experimental"`
}

// GetDockerCompleteConfig 获取Docker的完整配置信息
func (d *DockerHelper) GetDockerCompleteConfig() (DockerCompleteConfig, error) {
	cli := d.client

	info, err := cli.Info(context.Background())
	if err != nil {
		return DockerCompleteConfig{}, fmt.Errorf("获取Docker基本信息失败: %w", err)
	}

	osType := runtime.GOOS
	socketPath := ""
	configFilePath := ""

	switch osType {
	case "linux":
		socketPath = "/var/run/docker.sock"
		configFilePath = "/etc/docker/daemon.json"
	case "windows":
		socketPath = "npipe:////./pipe/docker_engine"
		configFilePath = "C:\\ProgramData\\docker\\config\\daemon.json"
	case "darwin":
		socketPath = "/var/run/docker.sock"
		configFilePath = "~/Library/Group Containers/group.com.docker/settings.json"
	default:
		socketPath = "未知操作系统的默认路径"
		configFilePath = "未知操作系统的配置文件路径"
	}

	registryConfig := DockerRegistryConfig{
		RegistryMirrors:    []string{},
		InsecureRegistries: []string{},
		AllowedRegistries:  []string{},
		BlockedRegistries:  []string{},
		RegistryConfig:     make(map[string]interface{}),
	}

	daemonConfig := struct {
		RegistryMirrors    []string               `json:"registry-mirrors"`
		InsecureRegistries []string               `json:"insecure-registries"`
		AllowedRegistries  []string               `json:"allowed-registries"`
		BlockedRegistries  []string               `json:"blocked-registries"`
		RegistryConfig     map[string]interface{} `json:"registry-config"`
		Debug              bool                   `json:"debug"`
		LogLevel           string                 `json:"log-level"`
		Experimental       bool                   `json:"experimental"`
		Bridge             string                 `json:"bridge"`
		DefaultNetwork     string                 `json:"default-network"`
	}{}

	if configFilePath != "" {
		if osType == "darwin" {
			configFilePath = strings.Replace(configFilePath, "~", os.Getenv("HOME"), 1)
		}

		data, err := os.ReadFile(configFilePath)
		if err != nil {
			if !os.IsNotExist(err) {
				fmt.Printf("警告: 读取配置文件失败 %s: %v\n", configFilePath, err)
			}
		} else {
			if err := json.Unmarshal(data, &daemonConfig); err != nil {
				fmt.Printf("警告: 解析配置文件失败 %s: %v\n", configFilePath, err)
			} else {
				if daemonConfig.RegistryMirrors != nil {
					registryConfig.RegistryMirrors = daemonConfig.RegistryMirrors
				}
				if daemonConfig.InsecureRegistries != nil {
					registryConfig.InsecureRegistries = daemonConfig.InsecureRegistries
				}
				if daemonConfig.AllowedRegistries != nil {
					registryConfig.AllowedRegistries = daemonConfig.AllowedRegistries
				}
				if daemonConfig.BlockedRegistries != nil {
					registryConfig.BlockedRegistries = daemonConfig.BlockedRegistries
				}
				if daemonConfig.RegistryConfig != nil {
					registryConfig.RegistryConfig = daemonConfig.RegistryConfig
				}
			}
		}
	}

	var networkNames []string
	networkList, err := cli.NetworkList(context.Background(), types.NetworkListOptions{})
	if err == nil {
		for _, net := range networkList {
			networkNames = append(networkNames, net.Name)
		}
	} else {
		fmt.Printf("警告: 获取网络列表失败: %v\n", err)
		networkNames = []string{}
	}

	graphDriverInfo := make(map[string]string)
	for _, status := range info.DriverStatus {
		if len(status) == 2 {
			graphDriverInfo[status[0]] = status[1]
		}
	}

	return DockerCompleteConfig{
		GeneralInfo:    info,
		SocketPath:     socketPath,
		ConfigFilePath: configFilePath,
		RegistryConfig: registryConfig,
		NetworkConfig: DockerNetworkConfig{
			Bridge:         daemonConfig.Bridge,
			DefaultNetwork: daemonConfig.DefaultNetwork,
			Networks:       networkNames,
		},
		StorageConfig: DockerStorageConfig{
			Driver:          info.Driver,
			DriverStatus:    info.DriverStatus,
			RootDir:         info.DockerRootDir,
			GraphDriverInfo: graphDriverInfo,
		},
		DebugMode:    daemonConfig.Debug,
		LogLevel:     daemonConfig.LogLevel,
		Experimental: daemonConfig.Experimental || info.ExperimentalBuild,
	}, nil
}
