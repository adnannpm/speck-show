package checker

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
)

type TempInfo struct {
	SensorKey   string  `json:"sensor_key"`
	Temperature float64 `json:"temperature"`
	High        float64 `json:"high,omitempty"`
	Critical    float64 `json:"critical,omitempty"`
}

type SpecData struct {
	OS            string `json:"os"`
	Hostname      string `json:"hostname"`
	Kernel        string `json:"kernel"`
	Uptime        string `json:"uptime"`
	Shell         string `json:"shell"`

	CPU            string  `json:"cpu"`
	PhysicalCores  int     `json:"physical_cores"`
	LogicalCores   int     `json:"logical_cores"`
	CPUUsage       float64 `json:"cpu_usage"`
	CPUTemperature float64 `json:"cpu_temperature"`

	RAMUsedGB  float64 `json:"ram_used_gb"`
	RAMTotalGB float64 `json:"ram_total_gb"`
	RAMPercent float64 `json:"ram_percent"`

	SwapUsedGB  float64 `json:"swap_used_gb"`
	SwapTotalGB float64 `json:"swap_total_gb"`
	SwapPercent float64 `json:"swap_percent"`

	DiskUsedGB  float64 `json:"disk_used_gb"`
	DiskTotalGB float64 `json:"disk_total_gb"`
	DiskPercent float64 `json:"disk_percent"`

	Temperatures []TempInfo `json:"temperatures"`
}

func Spek() (*SpecData, error) {
	data := &SpecData{
		Temperatures: []TempInfo{},
	}

	hostInfo, err := host.Info()
	if err != nil {
		return nil, err
	}

	data.OS = fmt.Sprintf("%s %s (%s)", hostInfo.OS, hostInfo.PlatformVersion, runtime.GOARCH)
	data.Hostname = hostInfo.Hostname
	data.Kernel = hostInfo.KernelVersion
	data.Uptime = formatUptime(hostInfo.Uptime)

	cpuInfos, _ := cpu.Info()
	if len(cpuInfos) > 0 {
		data.CPU = strings.TrimSpace(cpuInfos[0].ModelName)
	}

	data.PhysicalCores, _ = cpu.Counts(false)
	data.LogicalCores, _ = cpu.Counts(true)

	cpuPercent, _ := cpu.Percent(200*time.Millisecond, false)
	if len(cpuPercent) > 0 {
		data.CPUUsage = cpuPercent[0]
	}

	// Fetch hardware temperatures
	if rawTemps, err := sensors.SensorsTemperatures(); err == nil {
		var cpuTempSum float64
		var cpuTempCount int

		for _, t := range rawTemps {
			info := TempInfo{
				SensorKey:   t.SensorKey,
				Temperature: t.Temperature,
				High:        t.High,
				Critical:    t.Critical,
			}
			data.Temperatures = append(data.Temperatures, info)

			keyLower := strings.ToLower(t.SensorKey)
			if strings.Contains(keyLower, "cpu") ||
				strings.Contains(keyLower, "coretemp") ||
				strings.Contains(keyLower, "k10temp") ||
				strings.Contains(keyLower, "zenpower") ||
				strings.Contains(keyLower, "package_id") ||
				strings.Contains(keyLower, "core") {
				if t.Temperature > 0 {
					cpuTempSum += t.Temperature
					cpuTempCount++
				}
			}
		}

		if cpuTempCount > 0 {
			data.CPUTemperature = cpuTempSum / float64(cpuTempCount)
		} else if len(data.Temperatures) > 0 {
			// Fallback to first sensor if no explicit CPU key matched
			data.CPUTemperature = data.Temperatures[0].Temperature
		}
	}

	if vMem, err := mem.VirtualMemory(); err == nil {
		data.RAMUsedGB = float64(vMem.Used) / 1024 / 1024 / 1024
		data.RAMTotalGB = float64(vMem.Total) / 1024 / 1024 / 1024
		data.RAMPercent = vMem.UsedPercent
	}

	if swap, _ := mem.SwapMemory(); swap != nil {
		data.SwapUsedGB = float64(swap.Used) / 1024 / 1024 / 1024
		data.SwapTotalGB = float64(swap.Total) / 1024 / 1024 / 1024
		data.SwapPercent = swap.UsedPercent
	}

	if diskUsage, err := disk.Usage("/"); err == nil {
		data.DiskUsedGB = float64(diskUsage.Used) / 1024 / 1024 / 1024
		data.DiskTotalGB = float64(diskUsage.Total) / 1024 / 1024 / 1024
		data.DiskPercent = diskUsage.UsedPercent
	}

	data.Shell = os.Getenv("SHELL")
	if data.Shell == "" {
		data.Shell = os.Getenv("ComSpec")
	}

	return data, nil
}

func formatUptime(uptimeSec uint64) string {                             
    if uptimeSec == 0 {                                                     
        return "N/A"                                                            
    }                                                                       
    days := uptimeSec / 86400                                               
    hours := (uptimeSec % 86400) / 3600                                     
    mins := (uptimeSec % 3600) / 60                                         

    parts := []string{}                                                     
    if days > 0 {                                                           
        parts = append(parts, fmt.Sprintf("%dd", days))                         
    }                                                                       
    if hours > 0 || days > 0 {                                              
        parts = append(parts, fmt.Sprintf("%dh", hours))                        
    }                                                                       
    parts = append(parts, fmt.Sprintf("%dm", mins))                         

    return strings.Join(parts, " ")                                         
}  