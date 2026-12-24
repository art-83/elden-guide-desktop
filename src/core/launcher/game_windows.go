package launcher

import (
	"context"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const me3Name = "me3.exe"

type system struct{}

func System() Game { return system{} }

func processes() []uint32 {
	list, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(list)
	var found []uint32
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(list, &entry); err == nil; err = windows.Process32Next(list, &entry) {
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), executable) {
			found = append(found, entry.ProcessID)
		}
	}
	return found
}

func (system) Running() bool { return len(processes()) > 0 }

func loaded(process uint32, library string) bool {
	list, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPMODULE, process)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(list)
	module := windows.ModuleEntry32{}
	module.Size = uint32(unsafe.Sizeof(module))
	for err = windows.Module32First(list, &module); err == nil; err = windows.Module32Next(list, &module) {
		if strings.EqualFold(windows.UTF16ToString(module.ExePath[:]), library) {
			return true
		}
	}
	return false
}

func (system) Loaded(library string) bool {
	for _, process := range processes() {
		if loaded(process, library) {
			return true
		}
	}
	return false
}

func me3Arguments(string) []string { return nil }

func hide(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// The game must outlive the desktop app.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}

func (system) Terminate(ctx context.Context, library string) error {
	for _, pid := range processes() {
		if !loaded(pid, library) {
			continue
		}
		handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
		if err != nil {
			return err
		}
		defer windows.CloseHandle(handle)
		if !loaded(pid, library) {
			return ErrGameClosed
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return windows.TerminateProcess(handle, 1)
	}
	return ErrGameClosed
}
