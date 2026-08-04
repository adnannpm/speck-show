package internal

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

const (                                                                  
        ColorReset   = "\033[0m"                                                
        ColorBold    = "\033[1m"                                                
        ColorCyan    = "\033[36m"                                               
        ColorGreen   = "\033[32m"                                               
        ColorYellow  = "\033[33m"                                               
        ColorBlue    = "\033[34m"                                               
        ColorMagenta = "\033[35m"                                               
        ColorGray    = "\033[90m"                                               
        ColorRed     = "\033[31m"                                               
    ) 

func Spek() {
	hostInfo, err := host.Info()
	hostname := "N/A"
	kernelVersion := "N/A"
	osName := runtime.GOOS
	osVersion := ""
	var uptimeSec uint64 = 0

	if err == nil && hostInfo != nil {
		hostname = hostInfo.Hostname
		kernelVersion = hostInfo.KernelVersion
		osName = hostInfo.OS
		osVersion = hostInfo.PlatformVersion
		uptimeSec = hostInfo.Uptime
	}

	cpuInfos, err := cpu.Info()
	cpuModel := "Unknown CPU"
	if err == nil && len(cpuInfos) > 0 {
		cpuModel = strings.TrimSpace(cpuInfos[0].ModelName)
	}

	physicalCores, _ := cpu.Counts(false)
	logicalCores, _ := cpu.Counts(true)
	cpuPercent, _ := cpu.Percent(200 * time.Millisecond, false)
	cpuUsage := 0.0
	if len(cpuPercent) > 0 {
		cpuUsage = cpuPercent[0]
	}

	// 3. Fetch Memory (RAM & Swap)                                         
        vMem, errMem := mem.VirtualMemory()                                     
        swapMem, _ := mem.SwapMemory()                                          
                                                                             
        // 4. Fetch Disk Storage                                                
        diskUsage, errDisk := disk.Usage("/")                                   
                                                                             
        // 5. Environment Info                                                  
        shell := os.Getenv("SHELL")                                             
        if shell == "" {                                                        
            shell = os.Getenv("ComSpec") // Fallback untuk Windows                  
        }                                                                       
                                                                             
        // Header Banner                                                        
        fmt.Println()                                                           
        fmt.Printf("%s%s┌─────────────────────────────────────────────────────────────┐ %s\n", ColorBold, ColorCyan, ColorReset)                                   
        fmt.Printf("%s%s│                      SPEK SYSTEM SHOW             	      │ %s\n", ColorBold, ColorCyan, ColorReset)                                  
        fmt.Printf("%s%s└─────────────────────────────────────────────────────────────┘ %s\n", ColorBold, ColorCyan, ColorReset)                                   
        fmt.Println()                                                          

        printInfo("OS", fmt.Sprintf("%s %s (%s)", osName, osVersion, runtime.GOARCH), ColorGreen)                                                       
        printInfo("Hostname", hostname, ColorGreen)                             
        printInfo("Kernel", kernelVersion, ColorGreen)                              
        printInfo("Uptime", formatUptime(uptimeSec), ColorGreen)                
        if shell != "" {                                                        
            printInfo("Shell", shell, ColorGreen)                                   
        }                                                                       

        fmt.Printf("%s───────────────────────────────────────────────────────────%s\n", ColorGray, ColorReset)                                                     

        // 2. CPU Info                                                          
        printInfo("CPU", cpuModel, ColorYellow)                                 
        if physicalCores > 0 || logicalCores > 0 {                              
            printInfo("Cores", fmt.Sprintf("%d Physical / %d Logical Cores", physicalCores, logicalCores), ColorYellow)                                 
        }                                                                       
        printInfo("CPU Load", fmt.Sprintf("%.1f%% [%s]", cpuUsage, createProgressBar(cpuUsage, 15)), colorByUsage(cpuUsage))                  

        fmt.Printf("%s───────────────────────────────────────────────────────────%s\n", ColorGray, ColorReset)                                                     

        // 3. Memory Info                                                       
        if errMem == nil && vMem != nil {                                       
            usedGB := float64(vMem.Used) / 1024 / 1024 / 1024                       
            totalGB := float64(vMem.Total) / 1024 / 1024 / 1024                     
            ramPercent := vMem.UsedPercent                                          

            ramStr := fmt.Sprintf("%.2f GB / %.2f GB (%.1f%%) [%s]",                
                usedGB, totalGB, ramPercent, createProgressBar(ramPercent, 15))         
            printInfo("RAM Memory", ramStr, colorByUsage(ramPercent))               
        }                                                                       

        if swapMem != nil && swapMem.Total > 0 {                                
            swapUsedGB := float64(swapMem.Used) / 1024 / 1024 / 1024                
            swapTotalGB := float64(swapMem.Total) / 1024 / 1024 / 1024              
            swapPercent := swapMem.UsedPercent                                      

            swapStr := fmt.Sprintf("%.2f GB / %.2f GB (%.1f%%)", swapUsedGB, swapTotalGB, swapPercent)                                                  
            printInfo("Swap Memory", swapStr, ColorMagenta)                         
        }                                                                       

        fmt.Printf("%s───────────────────────────────────────────────────────────%s\n", ColorGray, ColorReset)                                                     
                                                                             
        // 4. Storage Info                                                      
        if errDisk == nil && diskUsage != nil {                                 
            diskUsedGB := float64(diskUsage.Used) / 1024 / 1024 / 1024              
            diskTotalGB := float64(diskUsage.Total) / 1024 / 1024 / 1024            
            diskPercent := diskUsage.UsedPercent                                    
                                                                             
            storageStr := fmt.Sprintf("%.2f GB / %.2f GB (%.1f%%) [%s]",            
                diskUsedGB, diskTotalGB, diskPercent,
createProgressBar(diskPercent,     
  15))                                                                       
            printInfo("Storage (/)", storageStr, colorByUsage(diskPercent))         
        }                                                                       
                                                                             
        fmt.Println()                                                           
    }                                                                        
                                                                             
    func printInfo(label, val, valColor string) {                            
        fmt.Printf("  %s%-12s%s : %s%s%s\n", ColorBold, label, ColorReset,      
  valColor, val, ColorReset)                                                 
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
                                                                             
    func createProgressBar(percent float64, width int) string {              
        if percent < 0 {                                                        
            percent = 0                                                             
        } else if percent > 100 {                                               
            percent = 100                                                           
        }                                                                       
        filled := int((percent / 100.0) * float64(width))                       
        if filled > width {                                                     
            filled = width                                                          
        }                                                                       
        empty := width - filled                                                 
        return strings.Repeat("█", filled) + strings.Repeat("░", empty)         
    }                                                                        
                                                                             
    func colorByUsage(percent float64) string {                              
        if percent > 85.0 {                                                     
            return ColorRed                                                         
        } else if percent > 60.0 {                                              
            return ColorYellow                                                      
        }                                                                       
        return ColorGreen                                                       
    }
