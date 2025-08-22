package utils

import (
	"fmt"
	"net"
	"strconv"
)

// 获取外网ip
func GetExternalIP() (string, error) {
	client := NewApiClient().SetDebug(false)
	params := map[string]interface{}{}
	resp, err := client.PostJSON("/ip", params)
	if err != nil {
		return "",fmt.Errorf("请求外网地址失败: %v", err)
	}

	if resp.Code != 10000 {
		return "",fmt.Errorf("业务处理失败，错误码: %s，错误信息：%s", strconv.Itoa(resp.Code), resp.Msg)
	}

	return resp.Data.(string),nil
}

// 获取内网ip
func GetInternalIP() (string, error) {
	var internalIPs []string

	internal := ""
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			
			for _, addr := range addrs {
				var ip net.IP
				switch v := addr.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				
				if ip == nil || ip.IsLoopback() || ip.To4() == nil {
					continue
				}
				
				internalIPs = append(internalIPs, ip.String())
			}
		}
		
		if len(internalIPs) > 0 {
			internal = internalIPs[0]
		}
	}

	return internal,nil
}