package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"time"
)

const address = "127.0.0.1:5252"

func init() {
	server = func() {
		l, e := net.Listen("tcp", address)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			return
		}
		defer l.Close()
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			c.SetReadDeadline(time.Now().Add(5 * time.Second))
			data, e := io.ReadAll(io.LimitReader(c, 65))
			c.Close()
			if e == nil && len(data) <= 64 && analyse(string(data)) {
				fmt.Println("The data was accepted")
			} else {
				fmt.Println("Error: The data was not accepted")
			}
		}
	}
	send = func(n int) {
		for {
			c, e := net.DialTimeout("tcp", address, time.Second)
			if e == nil {
				c.SetWriteDeadline(time.Now().Add(time.Second))
				_, e = io.WriteString(c, strconv.Itoa(n))
				c.Close()
				if e == nil {
					return
				}
			}
			fmt.Fprintln(os.Stderr, e)
			time.Sleep(time.Second)
		}
	}
}
