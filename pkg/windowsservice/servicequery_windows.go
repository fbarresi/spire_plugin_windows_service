//go:build windows

package windowsservice

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// serviceQuery implements serviceQueryer using the Windows Service Control
// Manager (SCM) API. It enumerates all Win32 services known to the SCM and
// matches the requested process ID against each service's process ID.
type serviceQuery struct{}

func newServiceQuery() serviceQueryer {
	return &serviceQuery{}
}

func (q *serviceQuery) LookupServiceName(pid uint32) (string, bool, error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		return "", false, fmt.Errorf("failed to open service control manager: %w", err)
	}
	defer windows.CloseServiceHandle(scm)

	services, err := enumServicesStatusProcess(scm)
	if err != nil {
		return "", false, fmt.Errorf("failed to enumerate services: %w", err)
	}

	for _, svc := range services {
		if svc.ServiceStatusProcess.ProcessId == pid {
			return windows.UTF16PtrToString(svc.ServiceName), true, nil
		}
	}

	return "", false, nil
}

// enumServicesStatusProcess enumerates all Win32 services (in any state)
// registered with the given SCM handle, returning their status and owning
// process id.
func enumServicesStatusProcess(scm windows.Handle) ([]windows.ENUM_SERVICE_STATUS_PROCESS, error) {
	var (
		bytesNeeded      uint32
		servicesReturned uint32
		resumeHandle     uint32
		buf              []byte
	)

	for {
		var p *byte
		if len(buf) > 0 {
			p = &buf[0]
		}

		err := windows.EnumServicesStatusEx(
			scm,
			windows.SC_ENUM_PROCESS_INFO,
			windows.SERVICE_WIN32,
			windows.SERVICE_STATE_ALL,
			p,
			uint32(len(buf)),
			&bytesNeeded,
			&servicesReturned,
			&resumeHandle,
			nil,
		)
		if err == nil {
			break
		}
		if err != syscall.ERROR_MORE_DATA {
			return nil, err
		}
		buf = make([]byte, bytesNeeded)
	}

	if servicesReturned == 0 {
		return nil, nil
	}

	entries := unsafe.Slice((*windows.ENUM_SERVICE_STATUS_PROCESS)(unsafe.Pointer(&buf[0])), int(servicesReturned))
	result := make([]windows.ENUM_SERVICE_STATUS_PROCESS, len(entries))
	copy(result, entries)
	return result, nil
}
