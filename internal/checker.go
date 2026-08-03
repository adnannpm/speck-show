package internal

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

func Spek() {
	info, _ := cpu.Info()
	v, _ := mem.VirtualMemory()
	myOs, _ := host.Info()
	strg, _ := disk.Usage("/")

	fmt.Println("-+---------------------------------------------+-")
	if len(info) > 0 {
		c := info[0]
		fmt.Println(c.ModelName)
	}

	fmt.Println("Ram: ", v.Total)
	fmt.Println("hostname: ", myOs.Hostname)
	fmt.Println("Kernel Version: ", myOs.KernelVersion)
	fmt.Println("OS: ", myOs.OS)
	fmt.Println("OS Version: ", myOs.PlatformVersion)
	fmt.Printf("Storage: %2.f GB \n", float64(strg.Total)/1024/1024/1024)
	fmt.Println("-+---------------------------------------------+-")
}