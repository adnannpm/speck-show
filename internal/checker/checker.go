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
)

type SpecData struct {
    OS              string
    Hostname        string
    Kernel          string
    Uptime          string
    Shell           string

    CPU             string
    PhysicalCores   int
    LogicalCores    int
    CPUUsage        float64

    RAMUsedGB       float64
    RAMTotalGB      float64
    RAMPercent      float64

    SwapUsedGB      float64
    SwapTotalGB     float64
    SwapPercent     float64

    DiskUsedGB      float64
    DiskTotalGB     float64
    DiskPercent     float64
}

func Spek() (*SpecData, error) {
    data := &SpecData{}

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