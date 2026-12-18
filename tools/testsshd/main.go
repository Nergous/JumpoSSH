// Command testsshd is a throw-away SSH server for manual tests of the menu:
// password auth, direct-tcpip forwarding (jump host) and an echo "shell".
//
//	go run ./tools/testsshd            # jump on :2201 (ju/jpass), target on :2200 (tu/tpass)
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

func main() {
	go listen(2201, "ju", "jpass")
	listen(2200, "tu", "tpass")
}

func listen(port int, user, pass string) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(priv)
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if c.User() == user && string(p) == pass {
			return nil, nil
		}
		return nil, errors.New("denied")
	}}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s as %s", ln.Addr(), user)
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go serve(c, cfg, user)
	}
}

func serve(c net.Conn, cfg *ssh.ServerConfig, user string) {
	sc, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	defer sc.Close()
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		switch nc.ChannelType() {
		case "direct-tcpip":
			var p struct {
				Host     string
				Port     uint32
				OrigHost string
				OrigPort uint32
			}
			if ssh.Unmarshal(nc.ExtraData(), &p) != nil {
				nc.Reject(ssh.ConnectionFailed, "bad payload")
				continue
			}
			dst, err := net.Dial("tcp", net.JoinHostPort(p.Host, strconv.Itoa(int(p.Port))))
			if err != nil {
				nc.Reject(ssh.ConnectionFailed, err.Error())
				continue
			}
			ch, creqs, _ := nc.Accept()
			go ssh.DiscardRequests(creqs)
			go func() { io.Copy(dst, ch); dst.Close() }()
			go func() { io.Copy(ch, dst); ch.Close() }()
		case "session":
			ch, creqs, _ := nc.Accept()
			go func() {
				for r := range creqs {
					if r.WantReply {
						r.Reply(r.Type == "pty-req" || r.Type == "shell" || r.Type == "window-change", nil)
					}
					if r.Type == "shell" {
						go shell(ch, user)
					}
				}
			}()
		default:
			nc.Reject(ssh.UnknownChannelType, "no")
		}
	}
}

// shell is a line editor good enough to type "hello" and "exit".
func shell(ch ssh.Channel, user string) {
	prompt := fmt.Sprintf("\x1b[32m%s@testsshd\x1b[0m:~$ ", user)
	// The Cyrillic sample deliberately checks that non-ASCII output renders correctly.
	fmt.Fprintf(ch, "Welcome to testsshd; non-ASCII output works too: привет, мир.\r\n")
	fmt.Fprintf(ch, "Last login: Thu Dec 17 18:52:41 2026 from 10.0.0.15\r\n\r\n")
	fmt.Fprintf(ch, "%s$ ls -la\r\n", user)
	fmt.Fprintf(ch, "total 48\r\n")
	fmt.Fprintf(ch, "drwxr-xr-x 6 %s %s 4096 Dec 17 18:40 \x1b[1;34m.\x1b[0m\r\n", user, user)
	fmt.Fprintf(ch, "drwxr-xr-x 3 root root 4096 Nov  2 09:12 \x1b[1;34m..\x1b[0m\r\n")
	fmt.Fprintf(ch, "-rw------- 1 %s %s  812 Dec 17 18:40 \x1b[0m.bash_history\r\n", user, user)
	fmt.Fprintf(ch, "drwxr-xr-x 4 %s %s 4096 Dec 10 11:03 \x1b[1;34mapp\x1b[0m\r\n", user, user)
	fmt.Fprintf(ch, "-rwxr-xr-x 1 %s %s 2210 Dec 12 15:27 \x1b[1;32mdeploy.sh\x1b[0m\r\n", user, user)
	fmt.Fprintf(ch, "-rw-r--r-- 1 %s %s 9120 Dec 16 22:01 \x1b[0mnginx.conf\r\n", user, user)
	fmt.Fprintf(ch, "-rw-r--r-- 1 %s %s  330 Dec 14 08:55 \x1b[1;31marchive.tar.gz\x1b[0m\r\n", user, user)
	fmt.Fprintf(ch, "lrwxrwxrwx 1 %s %s   11 Dec  1 10:00 \x1b[1;36mcurrent -> app/v2.4\x1b[0m\r\n", user, user)
	fmt.Fprintf(ch, "\x1b[33mWARNING:\x1b[0m disk usage at 81%%\r\n%s", prompt)
	var line []byte
	buf := make([]byte, 256)
	for {
		n, err := ch.Read(buf)
		if err != nil {
			return
		}
		for _, b := range buf[:n] {
			switch b {
			case '\r':
				cmd := strings.TrimSpace(string(line))
				line = line[:0]
				if cmd == "exit" {
					ch.Write([]byte("\r\nlogout\r\n"))
					ch.SendRequest("exit-status", false, ssh.Marshal(struct{ S uint32 }{0}))
					ch.Close()
					return
				}
				fmt.Fprintf(ch, "\r\nyou typed: %s\r\n%s", cmd, prompt)
			case 127:
				if len(line) > 0 {
					line = line[:len(line)-1]
					ch.Write([]byte("\b \b"))
				}
			default:
				line = append(line, b)
				ch.Write([]byte{b})
			}
		}
	}
}
