package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const defaultPort = "5555"

// Modell für den Bubbletea-State
type model struct {
	messages []string
	input    string
	conn     net.Conn
}

type message string

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if strings.TrimSpace(m.input) != "" {
				// Nachricht senden
				m.conn.Write([]byte(m.input + "\n"))
				m.messages = append(m.messages, lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Render("Du: ")+m.input)
				m.input = ""
			}
		case "backspace":
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		default:
			if len(msg.String()) == 1 {
				m.input += msg.String()
			}
		}
	case message:
		m.messages = append(m.messages, lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Render("Peer: ")+string(msg))
	}
	return m, nil
}

func (m model) View() string {
	chat := strings.Join(m.messages, "\n")
	return fmt.Sprintf("%s\n\n> %s", chat, m.input)
}

// ----------- Netzwerk ------------

func startServer(p *tea.Program) {
	ln, _ := net.Listen("tcp", ":"+defaultPort)
	conn, _ := ln.Accept()
	go handleIncoming(conn, p)
	p.Send(message("Verbunden mit Client!"))
}

func startClient(addr string, p *tea.Program) net.Conn {
	conn, _ := net.Dial("tcp", addr+":"+defaultPort)
	go handleIncoming(conn, p)
	p.Send(message("Mit Server verbunden!"))
	return conn
}

func handleIncoming(conn net.Conn, p *tea.Program) {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		p.Send(message(scanner.Text()))
	}
}

func main() {
	// Abfrage ob Server oder Client
	fmt.Print("Starte als (s)erver oder (c)lient? ")
	var choice string
	fmt.Scanln(&choice)

	var m model
	p := tea.NewProgram(m)

	if choice == "s" {
		go startServer(p)
	} else {
		fmt.Print("Server-IP: ")
		var ip string
		fmt.Scanln(&ip)
		conn := startClient(ip, p)
		m.conn = conn
		p = tea.NewProgram(m)
	}

	if err := p.Start(); err != nil {
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}
}
