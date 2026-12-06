package llama

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// Server membungkus proses llama-server lokal (HTTP OpenAI-compatible).
type Server struct {
	cmd     *exec.Cmd
	BaseURL string
	Port    int
	logPath string
}

// StartServer menjalankan llama-server untuk model tertentu dan menunggu
// sampai endpoint /health siap.
func StartServer(modelPath string, ctxSize int) (*Server, error) {
	port, err := freePort()
	if err != nil {
		return nil, fmt.Errorf("cari port bebas: %w", err)
	}
	if ctxSize <= 0 {
		ctxSize = 2048
	}

	args := []string{
		"-m", modelPath,
		"--host", "127.0.0.1",
		"--port", strconv.Itoa(port),
		"-c", strconv.Itoa(ctxSize),
		"--no-webui",
		"--log-disable",
		"--no-warmup",
	}

	cmd := exec.Command(Binary("llama-server"), args...)
	cmd.Env = libEnv()

	logFile, err := os.CreateTemp("", "a-termux-llama-*.log")
	if err != nil {
		return nil, fmt.Errorf("buat log server: %w", err)
	}
	cmd.Stdout = logFile
	cmd.Stderr = logFile

	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, fmt.Errorf("jalankan llama-server: %w", err)
	}

	s := &Server{
		cmd:     cmd,
		BaseURL: fmt.Sprintf("http://127.0.0.1:%d", port),
		Port:    port,
		logPath: logFile.Name(),
	}

	if err := s.waitReady(90 * time.Second); err != nil {
		s.Close()
		return nil, fmt.Errorf("%w (log: %s)", err, s.logPath)
	}
	return s, nil
}

func (s *Server) waitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		if s.cmd.ProcessState != nil {
			return fmt.Errorf("llama-server berhenti sebelum siap")
		}
		resp, err := client.Get(s.BaseURL + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("timeout menunggu llama-server siap")
}

// Close menghentikan proses llama-server.
func (s *Server) Close() error {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return nil
	}
	_ = s.cmd.Process.Signal(os.Interrupt)

	done := make(chan struct{})
	go func() {
		_ = s.cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = s.cmd.Process.Kill()
		<-done
	}
	return nil
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}
