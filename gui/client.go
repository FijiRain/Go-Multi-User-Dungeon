package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

type TAPClient interface {
	Send(cmd string) error
	Lines() <-chan string
	Close() error
}

type TCPClient struct {
	conn      net.Conn
	lines     chan string
	writeMu   sync.Mutex
	closeOnce sync.Once
}

func NewTCPClient(addr string) (*TCPClient, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	client := &TCPClient{conn: conn, lines: make(chan string, 64)}
	go client.readLoop()
	return client, nil
}

func (c *TCPClient) readLoop() {
	defer close(c.lines)
	scanner := bufio.NewScanner(c.conn)
	for scanner.Scan() {
		c.lines <- scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		log.Println("tcp read error:", err)
	}
}

func (c *TCPClient) Send(cmd string) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	clean := strings.TrimRight(cmd, "\r\n")
	_, err := fmt.Fprintf(c.conn, "%s\n", clean)
	if err != nil {
		return err
	}
	return nil
}

func (c *TCPClient) Lines() <-chan string {
	return c.lines
}

func (c *TCPClient) Close() error {
	var err error
	c.closeOnce.Do(func() {
		err = c.conn.Close()
	})
	return err
}
