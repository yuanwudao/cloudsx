package controllers

import (
	"path/filepath"
	"fmt"
	"golang.org/x/net/html"
	"net/http"
	"strconv"
	"strings"
	"os"
	"io"
	"os/exec"
	"path"
	"net/url"

	"github.com/gin-gonic/gin"

	"github.com/nabin13862715183/cloudsx/utils"
	"github.com/nabin13862715183/cloudsx/config"
)

// ShopController 应用商店控制器
type ShopController struct{}

// NewShopController 创建应用商店控制器实例
func NewShopController() *ShopController {
	return &ShopController{}
}

// GetSpuList 获取分类列表
func (uc *ShopController) GetSpuList(c *gin.Context) {
	client := utils.NewApiClient().SetDebug(false)
	params := map[string]interface{}{
		"offset": 0,
		"limit":  100,
		"catid":  22,
	}

	resp, err := client.PostJSON("/goods/spu/list", params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败: " + err.Error()})
		return
	}

	if resp.Code != 10000 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "业务处理失败，错误码: " + strconv.Itoa(resp.Code) + "，错误信息: " + resp.Msg})
		return
	}

	dataMap, ok := resp.Data.(map[string]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据格式错误"})
        return
    }

	listData, listExists := dataMap["list"]

	if !listExists {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据结构不完整"})
        return
    }

	list, ok := listData.([]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "列表格式错误"})
        return
    }

	filteredList := make([]map[string]interface{}, 0, len(list))
    for _, item := range list {
        // 类型断言：将每个元素转换为 map[string]interface{}
        itemMap, ok := item.(map[string]interface{})
        if !ok {
            continue // 跳过格式错误的元素
        }
        
        filteredItem := map[string]interface{}{
            "id":   itemMap["id"],
            "name": itemMap["name"],
            "sn":   itemMap["sn"],
        }
        filteredList = append(filteredList, filteredItem)
    }

	c.JSON(http.StatusOK,  filteredList)
}

// GetSkuList 获取商品列表
func (uc *ShopController) GetSkuList(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定分类ID"})
		return
	}

	offset := c.Query("offset")
	if offset == "" {
		offset = "0"
	}

	limit := c.Query("limit")
	if limit == "" {
		limit = "30"
	}

	client := utils.NewApiClient().SetDebug(false)
	params := map[string]interface{}{
		"offset": offset,
		"limit":  limit,
		"spu_id":  id,
	}

	resp, err := client.PostJSON("/goods/sku/list", params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败: " + err.Error()})
		return
	}

	if resp.Code != 10000 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "业务处理失败，错误码: " + strconv.Itoa(resp.Code) + "，错误信息: " + resp.Msg})
		return
	}

	type SkuItem struct {
        ID    	int    	`json:"id"`
        Name  	string 	`json:"name"`
        Image 	string 	`json:"image"`
        Price 	string 	`json:"price"`
        Url 	string 	`json:"url"`
        Desc 	string 	`json:"des"`
		Install bool  	`json:"install"`
    }

	dataMap, ok := resp.Data.(map[string]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据格式错误"})
        return
    }

	listData, ok := dataMap["list"].([]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "列表格式错误"})
        return
    }

	total, ok := dataMap["total"].(float64)
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "总数格式错误"})
        return
    }

	filteredList := make([]SkuItem, 0, len(listData))
    for _, item := range listData {
        itemMap, ok := item.(map[string]interface{})
        if !ok {
            continue
        }

		idVal, ok := itemMap["id"].(float64)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ID 格式错误"})
			return
		}

		idStr := strconv.FormatFloat(idVal, 'f', 0, 64)
		isInstalled, err := checkAppInstallationStatus(idStr)
		if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }

		var url string
		urls, ok := itemMap["urls"].([]interface{})
		if ok && len(urls) > 0 {
			if urlVal, ok := urls[0].(string); ok {
				url = urlVal
			}
		}
        
        filteredList = append(filteredList, SkuItem{
            ID:      int(itemMap["id"].(float64)),
            Name:    itemMap["name"].(string),
            Image:   itemMap["image"].(string),
			Price: 	 itemMap["price"].(string),
			Desc: 	 itemMap["description"].(string),
			Url: 	 url,
			Install: isInstalled,
        })
    }

	c.JSON(http.StatusOK, gin.H{
        "list":  filteredList,
        "total": int(total),
    })
}

// GetSkuInfo 获取指定商品信息
func (uc *ShopController) GetSkuInfo(c *gin.Context) {
	id := c.Param("id")
	client := utils.NewApiClient().SetDebug(true)
	params := map[string]interface{}{
		"id":  id,
	}
	
	resp, err := client.PostJSON("/goods/sku/info", params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败: " + err.Error()})
		return
	}

	if resp.Code != 10000 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "业务处理失败，错误码: " + strconv.Itoa(resp.Code) + "，错误信息: " + resp.Msg})
		return
	}

	type SkuInfo struct {
        ID        int    `json:"id"`
        Name      string `json:"name"`
        Image     string `json:"image"`
        SN        string `json:"sn"`
        Price     string `json:"price"`
        Content   string `json:"content"`
        Desc   	  string `json:"des"`
        Url 	  string `json:"url"`
        Installed bool 	 `json:"install"`
    }

	dataMap, ok := resp.Data.(map[string]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据格式错误"})
        return
    }

	imageURL := ""
    if images, ok := dataMap["images"].([]interface{}); ok && len(images) > 0 {
        if firstImage, ok := images[0].(string); ok {
            imageURL = firstImage
        }
    }

	isInstall, err := checkAppInstallationStatus(id)
	if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "检查应用安装状态失败"})
	}

	var url string
	urls, ok := dataMap["urls"].([]interface{})
	if ok && len(urls) > 0 {
		if urlVal, ok := urls[0].(string); ok {
			url = urlVal
		}
	}

	skuInfo := SkuInfo{
        ID:      	int(dataMap["id"].(float64)),
        Name:    	dataMap["name"].(string),
        Image:   	imageURL,
        SN:      	dataMap["sn"].(string),
        Price:   	dataMap["price"].(string),
        Desc: 		dataMap["des"].(string),
        Content: 	dataMap["content"].(string),
        Url: 	 	url,
		Installed:  isInstall,
    }
	
	c.JSON(http.StatusOK, skuInfo)
}

// InstallApp 安装应用
func (uc *ShopController) InstallApp(c *gin.Context) {
	id := c.Param("id")
	client := utils.NewApiClient().SetDebug(false)
	params := map[string]interface{}{
		"id":  id,
	}
	
	resp, err := client.PostJSON("/goods/sku/info", params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败: " + err.Error()})
		return
	}

	if resp.Code != 10000 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "业务处理失败，错误码: " + strconv.Itoa(resp.Code) + "，错误信息: " + resp.Msg})
		return
	}

	dataMap, ok := resp.Data.(map[string]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据格式错误"})
        return
    }

	downloadURL := ""
    if contentVal, ok := dataMap["content"].(string); ok {
        _, downloadURL = extractFirstCloudsxURL(contentVal)
    }

	cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
		return
	}
	
    shopDir := filepath.Join(cfg.Data, "shop")
    
    if _, err := os.Stat(shopDir); os.IsNotExist(err) {
        if err := os.MkdirAll(shopDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建shop目录失败" + err.Error()})
            return
        }
    }

	if downloadURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应商品没有下载地址"})
		return
	}

	ext := utils.GetFileExt(downloadURL)
	filename := utils.GetFileName(downloadURL)
	urlParse, err := url.Parse(downloadURL)
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "URL解析失败：" + err.Error()})
        return
    }

	urlParse.Path = path.Dir(urlParse.Path)
	urlDir := urlParse.String()
	sourcePath := urlDir + "/" + fmt.Sprintf("%s_install.%s", filename, ext)
	filePath := filepath.Join(shopDir, fmt.Sprintf("%s_install.%s", filename, ext))
	httpClient := &http.Client{}

	req, err := http.NewRequest("GET", sourcePath, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GET: " + err.Error()})
        return
	}

	response, err := httpClient.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "response: " + err.Error()})
        return
	}
	defer response.Body.Close()
	
	if response.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "HTTP请求失败: " + response.Status})
        return
	}

	out, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "下载脚本文件失败: " + err.Error()})
		return
	}

	_, err = io.Copy(out, response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "复制响应内容到文件失败: " + err.Error()})
		return
	}

	if err := out.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "关闭文件失败: " + err.Error()})
		return
	}
	
	err = os.Chmod(filePath, 0755)
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置文件权限失败: " + err.Error()})
        return
    }

	cmd := exec.Command(filePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "执行文件失败: " + err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{})
}

// RemoveApp 卸载应用
func (uc *ShopController) RemoveApp(c *gin.Context) {
	id := c.Param("id")
	client := utils.NewApiClient().SetDebug(false)
	params := map[string]interface{}{
		"id":  id,
	}
	
	resp, err := client.PostJSON("/goods/sku/info", params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败: " + err.Error()})
		return
	}

	if resp.Code != 10000 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "业务处理失败，错误码: " + strconv.Itoa(resp.Code) + "，错误信息: " + resp.Msg})
		return
	}

	dataMap, ok := resp.Data.(map[string]interface{})
    if !ok {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "数据格式错误"})
        return
    }

	downloadURL := ""
    if contentVal, ok := dataMap["content"].(string); ok {
        _, downloadURL = extractFirstCloudsxURL(contentVal)
    }

	cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
		return
	}
	
    shopDir := filepath.Join(cfg.Data, "shop")
    
    if _, err := os.Stat(shopDir); os.IsNotExist(err) {
        if err := os.MkdirAll(shopDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建shop目录失败" + err.Error()})
            return
        }
    }

	if downloadURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "对应商品没有下载地址"})
		return
	}

	ext := utils.GetFileExt(downloadURL)
	filename := utils.GetFileName(downloadURL)
	urlParse, err := url.Parse(downloadURL)
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "URL解析失败：" + err.Error()})
        return
    }

	urlParse.Path = path.Dir(urlParse.Path)
	urlDir := urlParse.String()
	sourcePath := urlDir + "/" + fmt.Sprintf("%s_uninstall.%s", filename, ext)
	filePath := filepath.Join(shopDir, fmt.Sprintf("%s_uninstall.%s", filename, ext))
	httpClient := &http.Client{}

	req, err := http.NewRequest("GET", sourcePath, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GET: " + err.Error()})
        return
	}

	response, err := httpClient.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "response: " + err.Error()})
        return
	}
	defer response.Body.Close()
	
	if response.StatusCode != http.StatusOK {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "HTTP请求失败: " + response.Status})
        return
	}

	out, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "下载脚本文件失败: " + err.Error()})
		return
	}

	_, err = io.Copy(out, response.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "复制响应内容到文件失败: " + err.Error()})
		return
	}

	if err := out.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "关闭文件失败: " + err.Error()})
		return
	}
	
	err = os.Chmod(filePath, 0755)
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置文件权限失败: " + err.Error()})
        return
    }

	cmd := exec.Command(filePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "执行文件失败: " + err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{})
}

// extractFirstCloudsxURL 提取第一个 cloudsx 标签中的 URL 并移除所有 cloudsx 标签
func extractFirstCloudsxURL(content string) (string, string) {
    var result strings.Builder
    firstURL := ""
    found := false
    
    doc, err := html.Parse(strings.NewReader(content))
    if err != nil {
        return content, ""
    }
    
    var traverse func(n *html.Node, skipLevel int)
    traverse = func(n *html.Node, skipLevel int) {
        if skipLevel > 0 {
            if n.Type == html.ElementNode {
                switch n.Data {
                case "html", "head":
                    for c := n.FirstChild; c != nil; c = c.NextSibling {
                        traverse(c, skipLevel)
                    }
                    return
                case "body":
                    for c := n.FirstChild; c != nil; c = c.NextSibling {
                        traverse(c, skipLevel-1)
                    }
                    return
                }
            }
        }
        
        switch n.Type {
			case html.ElementNode:
				switch n.Data {
				case "cloudsx":
					if !found {
						for c := n.FirstChild; c != nil; c = c.NextSibling {
							if c.Type == html.TextNode {
								url := strings.TrimSpace(c.Data)
								if url != "" {
									firstURL = url
									found = true
									break
								}
							}
						}
					}
					
					return
					
				default:
					result.WriteString("<" + n.Data)
					for _, attr := range n.Attr {
						result.WriteString(fmt.Sprintf(` %s="%s"`, attr.Key, html.EscapeString(attr.Val)))
					}
					result.WriteString(">")
					
					for c := n.FirstChild; c != nil; c = c.NextSibling {
						traverse(c, skipLevel)
					}
					
					if !selfClosingTags[n.Data] {
						result.WriteString("</" + n.Data + ">")
					}
				}
				
			case html.TextNode:
				result.WriteString(html.EscapeString(n.Data))
				
			case html.CommentNode:
				result.WriteString("<!--" + n.Data + "-->")
				
			default:
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					traverse(c, skipLevel)
				}
        }
    }
    
    traverse(doc, 1)
    
    return result.String(), firstURL
}

// 自闭合标签列表
var selfClosingTags = map[string]bool{
    "area":    true,
    "base":    true,
    "br":      true,
    "col":     true,
    "embed":   true,
    "hr":      true,
    "img":     true,
    "input":   true,
    "keygen":  true,
    "link":    true,
    "meta":    true,
    "param":   true,
    "source":  true,
    "track":   true,
    "wbr":     true,
}

// checkAppInstallationStatus 检查应用安装状态
func checkAppInstallationStatus(id string) (bool, error) {
    cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		return false, fmt.Errorf("配置未加载或数据目录字段为空")
	}
	
    shopDir := filepath.Join(cfg.Data, "shop")
    
    if _, err := os.Stat(shopDir); os.IsNotExist(err) {
        if err := os.MkdirAll(shopDir, 0755); err != nil {
            return false, fmt.Errorf("创建shop目录失败: %v", err)
        }
    }
    
    files, err := os.ReadDir(shopDir)
    if err != nil {
        return false, fmt.Errorf("读取shop目录失败: %v", err)
    }
    
    prefix := fmt.Sprintf("app_%s", id)
    
    for _, file := range files {
        if file.IsDir() {
            continue
        }
        
        fileName := file.Name()
        if strings.HasPrefix(fileName, prefix) {
            return true, nil
        }
    }
    
    return false, nil
}

// GetInstallNum 获取已安装的应用数量
func (uc *ShopController) GetInstallNum(c *gin.Context) {
	cfg := config.Get()

	if cfg == nil || cfg.Data == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置未加载或数据目录字段为空"})
		return
	}
	
    shopDir := filepath.Join(cfg.Data, "shop")
    
    if _, err := os.Stat(shopDir); os.IsNotExist(err) {
        if err := os.MkdirAll(shopDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Errorf("创建shop目录失败: %v", err)})
            return
        }
    }
    
    files, err := os.ReadDir(shopDir)
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Errorf("读取shop目录失败: %v", err)})
        return
    }

	c.JSON(http.StatusOK, gin.H{
		"num": len(files),
	})
}