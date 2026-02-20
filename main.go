package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// go run main.go cmd args
func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("bad command")
	}
}

// Namespaces restrict what we can SEE from inside the container
// C(control)Groups limit what resources we can USE from inside the container

func run() {
	fmt.Printf("running %v (pid=%d)\n", os.Args[2:], os.Getpid())

	// /proc/self/exe - run yourself
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// THIS ONLY WORKS ON LINUX
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS | syscall.CLONE_NEWUSER, // Adding the NEWUSER flag so we don't have to run the go program as root
		Unshareflags: syscall.CLONE_NEWNS,
		UidMappings: []syscall.SysProcIDMap{
			{ContainerID: 0, HostID: os.Getuid(), Size: 1},
		},
		GidMappings: []syscall.SysProcIDMap{
			{ContainerID: 0, HostID: os.Getgid(), Size: 1},
		},
	}

	must(cmd.Run())
}

func child() {
	fmt.Printf("running %v (pid=%d)\n", os.Args[2:], os.Getpid())

	cg()

	syscall.Sethostname([]byte("my-container"))
	syscall.Chroot("~/dev/test")
	syscall.Chdir("/")
	syscall.Mount("proc", "proc", "proc", 0, "")

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	must(cmd.Run())

	syscall.Unmount("/proc", 0)
}

func cg() {
	cgroups := "/sys/fs/cgroup/"
	pids := filepath.Join(cgroups, "pids")
	err := os.Mkdir(filepath.Join(pids, "ardit"), 0o755)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}
	must(os.WriteFile(filepath.Join(pids, "ardit/pids.max"), []byte("20"), 0o700))
	must(os.WriteFile(filepath.Join(pids, "ardit/notify_on_release"), []byte("1"), 0o700))
	must(os.WriteFile(filepath.Join(pids, "ardit/cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0o700))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
