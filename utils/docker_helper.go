package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"runtime"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"archive/tar"
	volumetypes "github.com/docker/docker/api/types/volume"
)

// DockerHelper Docker操作工具结构体
type DockerHelper struct {
	client  *client.Client
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewDockerHelper 创建Docker操作实例
func NewDockerHelper() (*DockerHelper, error) {
	ctx, cancel := context.WithCancel(context.Background())
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		cancel()
		return nil, fmt.Errorf("初始化Docker客户端失败: %w", err)
	}
	return &DockerHelper{
		client: cli,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

// Close 关闭客户端连接
func (d *DockerHelper) Close() error {
	d.cancel()
	return d.client.Close()
}

// ------------------------------ 容器操作 ------------------------------

// ContainerInfo 容器信息结构体
type ContainerInfo struct {
	ID         string
	Name       string
	Image      string
	Status     string
	IPAddress  string
	Ports      []string
	Created    string
	Command    string
	Networks   map[string]string // 网络名称 -> IP地址
	Running    bool
}

// CreateContainer 创建并启动容器
func (d *DockerHelper) CreateContainer(
	image string,
	name string,
	env []string,
	portMappings map[string]string, // 格式: 容器端口:主机端口 (如 "80/tcp": "8080")
	mounts map[string]string,       // 格式: 主机路径:容器路径 (如 "/data": "/app/data")
	networks []string,              // 要加入的网络列表
) (string, error) {
	// 解析端口映射
	portBindings := nat.PortMap{}
	exposedPorts := nat.PortSet{}
	for containerPort, hostPort := range portMappings {
		port := nat.Port(containerPort)
		exposedPorts[port] = struct{}{}
		portBindings[port] = []nat.PortBinding{
			{HostPort: hostPort},
		}
	}

	// 解析挂载
	mountPoints := []mount.Mount{}
	for hostPath, containerPath := range mounts {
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

	// 创建网络配置
	networkingConfig := &network.NetworkingConfig{
		EndpointsConfig: make(map[string]*network.EndpointSettings),
	}
	
	// 添加容器到指定网络
	for _, networkName := range networks {
		networkingConfig.EndpointsConfig[networkName] = &network.EndpointSettings{}
	}

	// 创建容器配置
	resp, err := d.client.ContainerCreate(d.ctx, &container.Config{
		Image:        image,
		Env:          env,
		ExposedPorts: exposedPorts,
	}, &container.HostConfig{
		PortBindings: portBindings,
		Mounts:       mountPoints,
		RestartPolicy: container.RestartPolicy{
			Name: "no",
		},
	}, networkingConfig, nil, name)

	if err != nil {
		return "", fmt.Errorf("创建容器失败: %w", err)
	}

	// 启动容器
	if err := d.client.ContainerStart(d.ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		// 启动失败时清理容器
		d.client.ContainerRemove(d.ctx, resp.ID, types.ContainerRemoveOptions{})
		return "", fmt.Errorf("启动容器失败: %w", err)
	}

	return resp.ID, nil
}

// ListContainers 列出容器
func (d *DockerHelper) ListContainers(all bool) ([]ContainerInfo, error) {
	containers, err := d.client.ContainerList(d.ctx, types.ContainerListOptions{
		All: all,
	})
	if err != nil {
		return nil, fmt.Errorf("获取容器列表失败: %w", err)
	}

	result := []ContainerInfo{}
	for _, c := range containers {
		// 获取容器详细信息（用于获取IP和网络）
		inspect, err := d.client.ContainerInspect(d.ctx, c.ID)
		if err != nil {
			continue // 忽略获取信息失败的容器
		}

		// 解析网络信息
		networks := make(map[string]string)
		for networkName, endpoint := range inspect.NetworkSettings.Networks {
			networks[networkName] = endpoint.IPAddress
		}

		// 解析端口信息
		ports := []string{}
		for _, p := range c.Ports {
			if p.PublicPort > 0 {
				ports = append(ports, fmt.Sprintf("%d->%d/%s", p.PublicPort, p.PrivatePort, p.Type))
			}
		}

		result = append(result, ContainerInfo{
			ID:         c.ID[:12], // 短ID
			Name:       strings.TrimPrefix(c.Names[0], "/"),
			Image:      c.Image,
			Status:     c.Status,
			IPAddress:  inspect.NetworkSettings.IPAddress,
			Ports:      ports,
			Created:    time.Unix(c.Created, 0).Format("2006-01-02 15:04:05"),
			Command:    c.Command,
			Networks:   networks,
			Running:    inspect.State.Running,
		})
	}

	return result, nil
}

// StopContainer 停止容器
func (d *DockerHelper) StopContainer(containerID string, timeout *time.Duration) error {
	return d.client.ContainerStop(d.ctx, containerID, timeout)
}

// RemoveContainer 删除容器
func (d *DockerHelper) RemoveContainer(containerID string, force bool) error {
	return d.client.ContainerRemove(d.ctx, containerID, types.ContainerRemoveOptions{
		Force: force,
	})
}

// RestartContainer 重启容器
func (d *DockerHelper) RestartContainer(containerID string, timeout *time.Duration) error {
	return d.client.ContainerRestart(d.ctx, containerID, timeout)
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

// PullImage 拉取镜像
func (d *DockerHelper) PullImage(image string) error {
	resp, err := d.client.ImagePull(d.ctx, image, types.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("拉取镜像失败: %w", err)
	}
	defer resp.Close()

	// 读取并输出拉取进度（可选）
	_, err = io.Copy(os.Stdout, resp)
	return err
}

// ListImages 列出镜像
func (d *DockerHelper) ListImages(all bool) ([]ImageInfo, error) {
	images, err := d.client.ImageList(d.ctx, types.ImageListOptions{
		All: all,
	})
	if err != nil {
		return nil, fmt.Errorf("获取镜像列表失败: %w", err)
	}

	result := []ImageInfo{}
	for _, img := range images {
		result = append(result, ImageInfo{
			ID:          img.ID[7:19], // 截取短ID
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
	_, err := d.client.ImageRemove(d.ctx, imageID, types.ImageRemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
	return err
}

// BuildImage 构建镜像
func (d *DockerHelper) BuildImage(contextDir, tag string) error {
	// 打包构建上下文
	tarReader, err := TarDirectory(contextDir)
	if err != nil {
		return fmt.Errorf("打包构建目录失败: %w", err)
	}
	defer tarReader.Close()

	// 构建镜像
	buildResp, err := d.client.ImageBuild(d.ctx, tarReader, types.ImageBuildOptions{
		Tags:         []string{tag},
		Dockerfile:   "Dockerfile",
		Remove:       true,
		ForceRemove:  true,
	})
	if err != nil {
		return fmt.Errorf("构建镜像失败: %w", err)
	}
	defer buildResp.Body.Close()

	// 输出构建日志
	decoder := json.NewDecoder(buildResp.Body)
	for {
		var log struct {
			Stream string `json:"stream"`
			Error  string `json:"error"`
		}
		if err := decoder.Decode(&log); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("解析构建日志失败: %w", err)
		}
		if log.Error != "" {
			return fmt.Errorf("构建错误: %s", log.Error)
		}
		if log.Stream != "" {
			fmt.Print(log.Stream)
		}
	}

	return nil
}

// ExportContainer 将容器文件系统导出为 tar 文件
func (d *DockerHelper) ExportContainer(containerID string, outputPath string) error {
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	content, err := d.client.ContainerExport(d.ctx, containerID)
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

	resp, err := d.client.ImageLoad(d.ctx, tarFile, false)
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
func (d *DockerHelper) CreateNetwork(name, driver, subnet, gateway string) error {
	ipamConfig := &network.IPAM{}
	
	// 如果提供了子网和网关，配置IPAM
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

	_, err := d.client.NetworkCreate(d.ctx, name, types.NetworkCreate{
		Driver: driver,
		IPAM:   ipamConfig,
	})
	
	return err
}

// ListNetworks 列出网络
func (d *DockerHelper) ListNetworks() ([]NetworkInfo, error) {
	networks, err := d.client.NetworkList(d.ctx, types.NetworkListOptions{})
	if err != nil {
		return nil, fmt.Errorf("获取网络列表失败: %w", err)
	}

	result := []NetworkInfo{}
	for _, net := range networks {
		ipamSubnet := ""
		ipamGateway := ""
		
		// 获取IPAM配置
		if len(net.IPAM.Config) > 0 {
			ipamSubnet = net.IPAM.Config[0].Subnet
			ipamGateway = net.IPAM.Config[0].Gateway
		}

		result = append(result, NetworkInfo{
			ID:          net.ID[:12], // 短ID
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
	return d.client.NetworkRemove(d.ctx, networkID)
}

// ConnectContainerToNetwork 将容器连接到网络
func (d *DockerHelper) ConnectContainerToNetwork(containerID, networkID string) error {
	return d.client.NetworkConnect(d.ctx, networkID, containerID, nil)
}

// DisconnectContainerFromNetwork 将容器从网络断开
func (d *DockerHelper) DisconnectContainerFromNetwork(containerID, networkID string, force bool) error {
	return d.client.NetworkDisconnect(d.ctx, networkID, containerID, force)
}

// InspectNetwork 获取网络详细信息
func (d *DockerHelper) InspectNetwork(networkID string) (types.NetworkResource, error) {
	return d.client.NetworkInspect(d.ctx, networkID, types.NetworkInspectOptions{})
}

// ------------------------------ 辅助函数 ------------------------------

// TarDirectory 将目录打包为tar流（用于镜像构建）
func TarDirectory(dir string) (io.ReadCloser, error) {
	reader, writer := io.Pipe()
	tarWriter := tar.NewWriter(writer)

	go func() {
		defer func() {
			tarWriter.Close()
			writer.Close()
		}()

		// 遍历目录并添加到tar包
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			// 跳过隐藏文件和目录
			if strings.HasPrefix(filepath.Base(path), ".") {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			// 创建tar头
			header, err := tar.FileInfoHeader(info, info.Name())
			if err != nil {
				return err
			}

			// 修正相对路径
			relPath, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			header.Name = relPath

			if err := tarWriter.WriteHeader(header); err != nil {
				return err
			}

			// 如果是文件，写入内容
			if !info.IsDir() {
				file, err := os.Open(path)
				if err != nil {
					return err
				}
				defer file.Close()
				_, err = io.Copy(tarWriter, file)
				return err
			}
			return nil
		})

		if err != nil {
			writer.CloseWithError(err)
		}
	}()

	return reader, nil
}

// ExportImage 将镜像导出为 tar 文件
func (d *DockerHelper) ExportImage(imageRef string, outputPath string) error {
	// 创建输出文件
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	// 导出镜像
	imageTar, err := d.client.ImageSave(d.ctx, []string{imageRef})
	if err != nil {
		return fmt.Errorf("导出镜像失败: %w", err)
	}
	defer imageTar.Close()

	// 复制内容到文件
	_, err = io.Copy(outFile, imageTar)
	if err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// ImportImage 从 tar 文件导入镜像
func (d *DockerHelper) ImportImage(tarPath string, repository string, tag string) error {
	tarFile, err := os.Open(tarPath)
	if err != nil {
		return fmt.Errorf("打开 tar 文件失败: %w", err)
	}
	defer tarFile.Close()

	// 构建完整的镜像引用 (格式: repository:tag)
	reference := repository
	if tag != "" {
		reference += ":" + tag
	}

	// 导入镜像
	importOptions := types.ImageImportOptions{
		Tag: tag, // 仅用于设置标签（如果需要覆盖 tar 中的标签）
	}
	
	response, err := d.client.ImageImport(d.ctx, types.ImageImportSource{
		Source:     tarFile,
		SourceName: tarPath,
	}, reference, importOptions) // 关键修改：在 srcName 参数中传递 reference
	if err != nil {
		return fmt.Errorf("导入镜像失败: %w", err)
	}
	defer response.Close()

	// 读取响应（可选）
	_, err = io.Copy(io.Discard, response)
	if err != nil {
		return fmt.Errorf("读取导入响应失败: %w", err)
	}

	return nil
}

// ParseImageReference 解析镜像引用为仓库名和标签
func (d *DockerHelper) ParseImageReference(ref string) (string, string) {
	if i := strings.LastIndex(ref, ":"); i > 0 {
		if !strings.Contains(ref[:i], "/") || strings.Contains(ref[:strings.LastIndex(ref[:i], "/")], ":") {
			return ref[:i], ref[i+1:]
		}
	}
	
	return ref, "latest"
}

// ------------------------------ 挂载管理操作 ------------------------------

// GetContainerMounts 获取容器的挂载信息
func (d *DockerHelper) GetContainerMounts(containerID string) ([]mount.Mount, error) {
	inspect, err := d.client.ContainerInspect(d.ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("获取容器信息失败: %w", err)
	}
	
	var mounts []mount.Mount
    for _, mp := range inspect.Mounts {
        m := mount.Mount{
            Type:     mount.Type(mp.Type),
            Source:   mp.Source,
            Target:   mp.Destination,
            ReadOnly: mp.RW,
        }
        mounts = append(mounts, m)
    }
    return mounts, nil
}

// AddContainerMount 向容器添加挂载
func (d *DockerHelper) AddContainerMount(containerID, hostPath, containerPath string) error {
	// 停止容器
    if err := d.StopContainer(containerID, nil); err != nil {
        return fmt.Errorf("停止容器失败: %w", err)
    }

    // 获取当前容器配置
    inspect, err := d.client.ContainerInspect(d.ctx, containerID)
    if err != nil {
        return fmt.Errorf("获取容器信息失败: %w", err)
    }

    // 解析新的挂载路径
    absHostPath, err := filepath.Abs(hostPath)
    if err != nil {
        return fmt.Errorf("解析主机路径失败: %w", err)
    }
    newMount := mount.Mount{
        Type:   mount.TypeBind,
        Source: absHostPath,
        Target: containerPath,
    }

    // 添加新的挂载到配置中
    inspect.HostConfig.Mounts = append(inspect.HostConfig.Mounts, newMount)

	// 提取原容器名称（Docker 中名称格式为 "/容器名"，需去除前缀 "/"）
    originalName := strings.TrimPrefix(inspect.Name, "/")
    if originalName == "" {
        return fmt.Errorf("无法获取原容器名称")
    }

	// 复制原容器的核心配置（确保新容器行为与原容器一致）
    containerConfig := &container.Config{
        Image:        inspect.Config.Image,
        Cmd:          inspect.Config.Cmd,
        Env:          inspect.Config.Env,
        WorkingDir:   inspect.Config.WorkingDir,
        Entrypoint:   inspect.Config.Entrypoint,
        ExposedPorts: inspect.Config.ExposedPorts,
        Labels:       inspect.Config.Labels, // 保留标签
        Volumes:      inspect.Config.Volumes, // 保留卷配置
        // 如需其他配置（如用户、健康检查等），在此补充
    }

    // 复制网络配置
    networkingConfig := &network.NetworkingConfig{
        EndpointsConfig: inspect.NetworkSettings.Networks,
    }

    // 删除旧容器
    if err := d.client.ContainerRemove(d.ctx, containerID, types.ContainerRemoveOptions{
        Force: true,
    }); err != nil {
        return fmt.Errorf("删除旧容器失败: %w", err)
    }

    // 创建新容器
    createResp, err := d.client.ContainerCreate(
        d.ctx,
        containerConfig,
        inspect.HostConfig,
        networkingConfig,
        nil,
        originalName,
    )
    if err != nil {
        return fmt.Errorf("创建新容器失败: %w", err)
    }

    // 启动新容器
    if err := d.client.ContainerStart(d.ctx, createResp.ID, types.ContainerStartOptions{}); err != nil {
        return fmt.Errorf("启动新容器失败: %w", err)
    }

    return nil
}

// RemoveContainerMount 从容器移除挂载
func (d *DockerHelper) RemoveContainerMount(containerID, containerPath string) error {
	// 停止容器
    if err := d.StopContainer(containerID, nil); err != nil {
        return fmt.Errorf("停止容器失败: %w", err)
    }

    // 获取当前容器配置
    inspect, err := d.client.ContainerInspect(d.ctx, containerID)
    if err != nil {
        return fmt.Errorf("获取容器信息失败: %w", err)
    }

    // 移除指定的挂载
    newMounts := []mount.Mount{}
    for _, m := range inspect.HostConfig.Mounts {
        if m.Target != containerPath {
            newMounts = append(newMounts, m)
        }
    }
    inspect.HostConfig.Mounts = newMounts
	originalName := strings.TrimPrefix(inspect.Name, "/")
    if originalName == "" {
        return fmt.Errorf("无法获取原容器名称")
    }

    // 创建一个新容器，使用更新后的配置
    containerConfig := &container.Config{
        Image:        inspect.Config.Image,
        Cmd:          inspect.Config.Cmd,
        Env:          inspect.Config.Env,
        WorkingDir:   inspect.Config.WorkingDir,
        Entrypoint:   inspect.Config.Entrypoint,
        ExposedPorts: inspect.Config.ExposedPorts,
		Labels:       inspect.Config.Labels, // 保留标签
        Volumes:      inspect.Config.Volumes, // 保留卷配置
        // 复制其他必要的配置...
    }

    // 复制网络配置
    networkingConfig := &network.NetworkingConfig{
        EndpointsConfig: inspect.NetworkSettings.Networks,
    }

    // 删除旧容器
    if err := d.client.ContainerRemove(d.ctx, containerID, types.ContainerRemoveOptions{
        Force: true,
    }); err != nil {
        return fmt.Errorf("删除旧容器失败: %w", err)
    }

    // 创建新容器
    createResp, err := d.client.ContainerCreate(
        d.ctx,
        containerConfig,
        inspect.HostConfig,
        networkingConfig,
        nil,
        originalName,
    )
    if err != nil {
        return fmt.Errorf("创建新容器失败: %w", err)
    }

    // 启动新容器
    if err := d.client.ContainerStart(d.ctx, createResp.ID, types.ContainerStartOptions{}); err != nil {
        return fmt.Errorf("启动新容器失败: %w", err)
    }

    return nil
}

// CreateVolume 创建 Docker 卷
func (d *DockerHelper) CreateVolume(name string, driver string, opts map[string]string) (types.Volume, error) {
	options := volumetypes.VolumeCreateBody{
		Name:       name,
		Driver:     driver,
		DriverOpts: opts,
	}
	
	volume, err := d.client.VolumeCreate(d.ctx, options)
	if err != nil {
		return types.Volume{}, fmt.Errorf("创建卷失败: %w", err)
	}
	return volume, nil
}

// RemoveVolume 删除 Docker 卷
func (d *DockerHelper) RemoveVolume(name string, force bool) error {
	err := d.client.VolumeRemove(d.ctx, name, force)
	if err != nil {
		return fmt.Errorf("删除卷失败: %w", err)
	}
	return nil
}

// ListVolumes 获取所有 Docker 卷
func (d *DockerHelper) ListVolumes() ([]types.Volume, error) {
	filter := filters.NewArgs()
	
	// 调用 VolumeList 方法
	result, err := d.client.VolumeList(d.ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("获取卷列表失败: %w", err)
	}
	
	volumes := make([]types.Volume, len(result.Volumes))
	for i, volPtr := range result.Volumes {
		if volPtr != nil {
			volumes[i] = *volPtr // 解引用指针
		}
	}
	
	return volumes, nil
}

// InspectVolume 获取卷详情
func (d *DockerHelper) InspectVolume(name string) (types.Volume, error) {
	volume, err := d.client.VolumeInspect(d.ctx, name)
	if err != nil {
		return types.Volume{}, fmt.Errorf("获取卷详情失败: %w", err)
	}
	return volume, nil
}

// PruneVolumes 清理未使用的卷
func (d *DockerHelper) PruneVolumes() (types.VolumesPruneReport, error) {
	filter := filters.NewArgs()
	report, err := d.client.VolumesPrune(d.ctx, filter)
	if err != nil {
		return types.VolumesPruneReport{}, fmt.Errorf("清理卷失败: %w", err)
	}
	return report, nil
}

// DockerRegistryConfig 镜像仓库相关配置
type DockerRegistryConfig struct {
	RegistryMirrors    []string          `json:"registry-mirrors"`
	InsecureRegistries []string          `json:"insecure-registries"`
	RegistryConfig     map[string]interface{} `json:"registry-config"`
	AllowedRegistries  []string          `json:"allowed-registries"`
	BlockedRegistries  []string          `json:"blocked-registries"`
}

// DockerNetworkConfig 网络相关配置
type DockerNetworkConfig struct {
	Bridge        string   `json:"bridge"`
	DefaultNetwork string   `json:"default-network"`
	Networks      []string `json:"networks"`
}

// DockerStorageConfig 存储相关配置
type DockerStorageConfig struct {
	Driver           string            `json:"driver"`
	DriverStatus     [][2]string       `json:"driver-status"`
	RootDir          string            `json:"root-dir"`
	GraphDriverInfo  map[string]string `json:"graph-driver-info"`
}

// DockerCompleteConfig 完整的Docker配置信息
type DockerCompleteConfig struct {
	GeneralInfo      types.Info          `json:"general-info"`
	SocketPath       string              `json:"socket-path"`
	ConfigFilePath   string              `json:"config-file-path"`
	RegistryConfig   DockerRegistryConfig `json:"registry-config"`
	NetworkConfig    DockerNetworkConfig  `json:"network-config"`
	StorageConfig    DockerStorageConfig  `json:"storage-config"`
	DebugMode        bool                `json:"debug-mode"`
	LogLevel         string              `json:"log-level"`
	Experimental     bool                `json:"experimental"`
}

// GetDockerCompleteConfig 获取Docker的完整配置信息
func (d *DockerHelper) GetDockerCompleteConfig() (DockerCompleteConfig, error) {
	cli := d.client

	// 获取基本信息
	info, err := cli.Info(context.Background())
	if err != nil {
		return DockerCompleteConfig{}, fmt.Errorf("获取Docker基本信息失败: %w", err)
	}

	// 确定操作系统相关路径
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

	// 初始化空的仓库配置结构，确保所有字段都有默认空值
	registryConfig := DockerRegistryConfig{
		RegistryMirrors:    []string{}, // 空数组
		InsecureRegistries: []string{}, // 空数组
		AllowedRegistries:  []string{}, // 空数组
		BlockedRegistries:  []string{}, // 空数组
		RegistryConfig:     make(map[string]interface{}), // 空对象
	}

	// 读取daemon.json配置文件
	daemonConfig := struct {
		RegistryMirrors   []string          `json:"registry-mirrors"`
		InsecureRegistries []string          `json:"insecure-registries"`
		AllowedRegistries []string          `json:"allowed-registries"`
		BlockedRegistries []string          `json:"blocked-registries"`
		RegistryConfig    map[string]interface{} `json:"registry-config"`
		Debug             bool              `json:"debug"`
		LogLevel          string            `json:"log-level"`
		Experimental      bool              `json:"experimental"`
		Bridge            string            `json:"bridge"`
		DefaultNetwork    string            `json:"default-network"`
	}{}

	// 尝试读取和解析配置文件
	if configFilePath != "" {
		// 处理macOS的路径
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
				// 只有当配置文件中有值时才覆盖默认空值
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

	// 获取网络列表
	var networks []string
	networkList, err := cli.NetworkList(context.Background(), types.NetworkListOptions{})
	if err == nil {
		for _, network := range networkList {
			networks = append(networks, network.Name)
		}
	} else {
		fmt.Printf("警告: 获取网络列表失败: %v\n", err)
		networks = []string{} // 确保网络列表为空数组而非nil
	}

	// 提取图形驱动相关信息
	graphDriverInfo := make(map[string]string)
	for _, status := range info.DriverStatus {
		if len(status) == 2 {
			graphDriverInfo[status[0]] = status[1]
		}
	}

	// 构建完整配置信息
	return DockerCompleteConfig{
		GeneralInfo: info,
		SocketPath:  socketPath,
		ConfigFilePath: configFilePath,
		RegistryConfig: registryConfig,
		NetworkConfig: DockerNetworkConfig{
			Bridge:        daemonConfig.Bridge,
			DefaultNetwork: daemonConfig.DefaultNetwork,
			Networks:      networks,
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
