package main

import (
	"bufio"
	"fmt"
	"os"
)

var send func(int)

func init() {
	client = func() {
		if len(os.Args) > 1 && os.Args[1] == "server" && server != nil {
			server()
			return
		}
		lines := make(chan string, 16)
		go func() {
			defer close(lines)
			s := bufio.NewScanner(os.Stdin)
			for s.Scan() {
				if valid(s.Text()) {
					lines <- s.Text()
				}
			}
			if s.Err() != nil {
				fmt.Fprintln(os.Stderr, s.Err())
			}
		}()
		for line := range lines {
			data, n := transform(line)
			fmt.Println(data)
			if send != nil {
				send(n)
			}
		}
	}
}
