package pi

import (
	"os"
	"strconv"
	"syscall"
	"unsafe"
)

// openTerminal returns the two ends of a new terminal: what a program sees as
// its terminal, and the other end, which reads what the program prints.
func openTerminal() (outside, inside *os.File, err error) {
	outside, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	var number uint32
	var locked int32
	if err = control(outside, syscall.TIOCGPTN, unsafe.Pointer(&number)); err == nil {
		err = control(outside, syscall.TIOCSPTLCK, unsafe.Pointer(&locked))
	}
	if err == nil {
		name := "/dev/pts/" + strconv.FormatUint(uint64(number), 10)
		inside, err = os.OpenFile(name, os.O_RDWR|syscall.O_NOCTTY, 0)
	}
	if err != nil {
		_ = outside.Close()
		return nil, nil, err
	}
	return outside, inside, nil
}

// control sends one request to a terminal.
func control(terminal *os.File, request uintptr, value unsafe.Pointer) error {
	connection, err := terminal.SyscallConn()
	if err != nil {
		return err
	}
	var failure syscall.Errno
	err = connection.Control(func(fd uintptr) {
		_, _, failure = syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(value))
	})
	if err != nil {
		return err
	}
	if failure != 0 {
		return failure
	}
	return nil
}
