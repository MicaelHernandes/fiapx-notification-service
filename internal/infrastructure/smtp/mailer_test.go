package smtp

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBuildMessage(t *testing.T) {
	msg := string(BuildMessage("no-reply@fiapx.local", "ana@fiapx.local", "Vídeo pronto", "linha 1\nlinha 2", time.Now()))

	for _, want := range []string{"To: ana@fiapx.local", "Subject: =?utf-8?q?", "\r\n\r\nlinha 1\r\nlinha 2"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q:\n%s", want, msg)
		}
	}
}

func TestSendDeliversToSMTPServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	received := make(chan string, 1)
	go fakeSMTPServer(listener, received)

	host, port, _ := net.SplitHostPort(listener.Addr().String())
	portNumber, _ := strconv.Atoi(port)
	mailer, err := NewMailer(host, portNumber, "FIAP X <no-reply@fiapx.local>", "", "")
	if err != nil {
		t.Fatal(err)
	}

	if err := mailer.Send(context.Background(), "ana@fiapx.local", "Oi", "corpo"); err != nil {
		t.Fatal(err)
	}
	if data := <-received; !strings.Contains(data, "corpo") || !strings.Contains(data, `From: "FIAP X" <no-reply@fiapx.local>`) {
		t.Errorf("data = %q", data)
	}
}

func TestNewMailerWithCredentialsUsesAuth(t *testing.T) {
	mailer, err := NewMailer("smtp.example.com", 587, "a@b.c", "user", "pass")
	if err != nil || mailer.auth == nil {
		t.Errorf("auth should be configured, err = %v", err)
	}
}

func TestNewMailerRejectsInvalidSender(t *testing.T) {
	if _, err := NewMailer("localhost", 25, "not an address", "", ""); err == nil {
		t.Error("expected error")
	}
}

func fakeSMTPServer(listener net.Listener, received chan<- string) {
	conn, err := listener.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	reader := bufio.NewReader(conn)
	write := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }

	write("220 fake ESMTP")
	var data strings.Builder
	inData := false
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		if inData {
			if line == ".\r\n" {
				inData = false
				received <- data.String()
				write("250 OK")
				continue
			}
			data.WriteString(line)
			continue
		}
		switch command := strings.ToUpper(strings.TrimSpace(line)); {
		case strings.HasPrefix(command, "EHLO"), strings.HasPrefix(command, "HELO"):
			write("250 fake")
		case command == "DATA":
			inData = true
			write("354 go ahead")
		case command == "QUIT":
			write("221 bye")
			return
		default:
			write("250 OK")
		}
	}
}
