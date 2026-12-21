package rpcline

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"

	"asimovbot/internal/protocol"
)

// Client conversa com um plugin por JSON-RPC, uma linha por mensagem.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	mu     sync.Mutex
	nextID atomic.Int64
}

func Start(command string, args []string) (*Client, error) {
	cmd := exec.Command(command, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	client := &Client{cmd: cmd, stdin: stdin, stdout: bufio.NewReader(stdout)}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return client, nil
}

func (c *Client) Call(method string, params any, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := int(c.nextID.Add(1))
	encoded, err := json.Marshal(protocol.NewRequest(id, method, params))
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(c.stdin, string(encoded)); err != nil {
		return err
	}
	for {
		line, err := c.stdout.ReadBytes('\n')
		if err != nil {
			return err
		}
		var response protocol.Response
		if err := json.Unmarshal(line, &response); err != nil {
			continue
		}
		if response.ID != id {
			continue
		}
		if response.Error != nil {
			return fmt.Errorf("rpc %s: %s", method, response.Error.Message)
		}
		if out == nil || len(response.Result) == 0 {
			return nil
		}
		return json.Unmarshal(response.Result, out)
	}
}

func (c *Client) Notify(method string, params any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	encoded, err := json.Marshal(protocol.NewNotification(method, params))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(c.stdin, string(encoded))
	return err
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.stdin.Close()
	return c.cmd.Wait()
}
