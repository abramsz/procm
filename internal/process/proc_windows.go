//go:build windows

package process

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// JobObject 是 Windows Job Object 句柄
var jobObject windows.Handle

func init() {
	// 创建 Job Object，设置为 KillOnJobClose
	job, err := windows.CreateJobObject(nil, nil)
	if err == nil {
		jobObject = job

		// 设置 JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		// 使用正确的结构体大小
		var limitInfo windows.JOBOBJECT_BASIC_LIMIT_INFORMATION
		limitInfo.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

		// 需要转换为 JOBOBJECT_EXTENDED_LIMIT_INFORMATION
		extInfo := convertToExtendedLimitInfo(limitInfo)

		_, err = windows.SetInformationJobObject(
			job,
			windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&extInfo)),
			uint32(unsafe.Sizeof(extInfo)),
		)
		if err != nil {
			fmt.Printf("[procm] warning: SetInformationJobObject failed: %v\n", err)
		}
	} else {
		fmt.Printf("[procm] warning: CreateJobObject failed: %v\n", err)
	}
}

// convertToExtendedLimitInfo 将 BASIC_LIMIT_INFORMATION 转换为 EXTENDED_LIMIT_INFORMATION
func convertToExtendedLimitInfo(basic windows.JOBOBJECT_BASIC_LIMIT_INFORMATION) windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION {
	// 这种转换方式依赖于 windows 包内部的实现
	// 如果不工作，我们直接使用自定义结构
	return windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: basic,
	}
}

func setupSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x00000008, // CREATE_NEW_PROCESS_GROUP
	}
}

// assignToJob 将进程分配到 Job Object
func assignToJob(process syscall.Handle) error {
	if jobObject == 0 {
		return nil
	}
	return windows.AssignProcessToJobObject(jobObject, windows.Handle(process))
}

// assignProcessToJob 将 exec.Cmd 分配的进程分配到 Job Object
func assignProcessToJob(cmd *exec.Cmd) {
	// 进程已启动，使用 PID 获取句柄
	assignToJob(syscall.Handle(cmd.Process.Pid))
}

func terminateProcess(pid int) error {
	// 先尝试正常终止（不带 /F）
	kill := exec.Command("taskkill", "/T", "/PID", strconv.Itoa(pid))
	kill.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := kill.Run(); err != nil {
		// 如果正常终止失败，尝试强制终止
		killForce := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid))
		killForce.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: 0x08000000,
		}
		if err := killForce.Run(); err != nil {
			return fmt.Errorf("taskkill 失败: %w", err)
		}
		return nil
	}
	// 正常终止成功，等待进程退出
	time.Sleep(500 * time.Millisecond)
	return nil
}

// Job Object 结构体定义
type jobObjectBasicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobObjectExtendedLimitInformation struct {
	BasicLimitInformation jobObjectBasicLimitInformation
	IoInformation         [32]byte
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}
