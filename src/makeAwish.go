package src

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	gitBubbletea "charm.land/wish/v2/bubbletea"
	"github.com/charmbracelet/ssh"
)

const host = "0.0.0.0"
const port = "22"

func Wish() {
	log.Println("hello wish")
	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		// why we need it
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			gitBubbletea.Middleware(teaHandler),
			activeterm.Middleware(),
		),
	)
	if err != nil {
		panic(err)
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	log.Println("Starting SSH server", "host", host, "port", port)
	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Panic("Could not start server", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Println("Stopping SSH server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer func() { cancel() }()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Panic("Could not stop server", "error", err)
	}

}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	width := pty.Window.Width
	now := time.Now().Local().String()
	textIn := textinput.New()
	textIn.Placeholder = "type your new task"
	textIn.SetWidth(50)
	m := model{
		tasks:  []taskT{{name: "hello world", createdAt: now}},
		textIn: textIn,
		width:  width,
		table:  true,
	}
	return m, []tea.ProgramOption{}

}

type taskT struct {
	name        string
	createdAt   string
	completedAt string
	completed   bool
}

type model struct {
	tasks  []taskT
	cursor int
	textIn textinput.Model
	width  int
	table  bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	val, ok := msg.(tea.KeyMsg)
	if ok {
		key := val.String()
		if key == "esc" {
			m.cursor = -1
			m.textIn.Reset()
			m.textIn.Blur()
			return m, nil
		}
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.textIn.Focused() == false {
			if key == "q" || key == "ctrl+c" {
				return m, tea.Quit
			}
			if key == "down" || key == "j" {
				if m.cursor < len(m.tasks)-1 {
					m.cursor = m.cursor + 1
					return m, nil
				}
			}
			if key == "up" || key == "k" {
				if m.cursor > 0 {
					m.cursor = m.cursor - 1
					return m, nil
				}
			}
			if key == "c" {
				if m.cursor != -1 {
					m.tasks[m.cursor].completed = true
					m.tasks[m.cursor].completedAt = time.Now().Local().String()
					return m, nil
				}
			}
			if key == "i" {
				m.textIn.Focus()
				return m, nil
			}
			if key == "t" {
				if m.table == false {
					m.table = true
				} else {
					m.table = false
				}
				return m, nil
			}
		}
		if key == "enter" {
			textVal := m.textIn.Value()
			if textVal != "" {
				newTask := taskT{
					name:      textVal,
					createdAt: time.Now().Local().String(),
				}
				m.tasks = append(m.tasks, newTask)
				m.textIn.Reset()
				m.textIn.Blur()
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.textIn, cmd = m.textIn.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) View() tea.View {
	line := []string{}
	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		PaddingTop(1).PaddingBottom(1).
		Width(m.width).Align(lipgloss.Center)

	line = append(line, style.Render("WELCOME TO TO_DO LIST"), "\n")
	if m.table == true {

		var (
			purple    = lipgloss.Color("99")
			gray      = lipgloss.Color("250")
			lightGray = lipgloss.Color("255")

			headerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Yellow).Bold(true).Align(lipgloss.Center)
			cellStyle    = lipgloss.NewStyle().Padding(1, 1).Width((m.width - 8) / 5)
			oddRowStyle  = cellStyle.Foreground(gray)
			evenRowStyle = cellStyle.Foreground(lightGray)
		)
		t := table.New().
			Border(lipgloss.RoundedBorder()).
			BorderStyle(lipgloss.NewStyle().Foreground(purple)).
			StyleFunc(func(row, col int) lipgloss.Style {
				switch {
				case row == table.HeaderRow:
					return headerStyle
				case row == m.cursor:
					return evenRowStyle
				default:
					return oddRowStyle
				}
			}).
			Headers("sr.no.", "task", "completed", "created at", "completed at").
			Rows()

		for i, val := range m.tasks {
			t.Row(strconv.Itoa(i), val.name, strconv.FormatBool(val.completed), val.createdAt, val.completedAt)
		}
		line = append(line, t.String())
	} else {
		for i, val := range m.tasks {
			if m.cursor == i {
				c := "--> " + val.name + "\t completed " + strconv.FormatBool(val.completed) + "\tcreated at " + val.createdAt + "\t completed at " + val.completedAt
				line = append(line, c)
			} else {
				c := val.name + "\t completed " + strconv.FormatBool(val.completed) + "\tcreated at " + val.createdAt + "\t completed at " + val.completedAt
				line = append(line, c)
			}
		}
	}
	line = append(line, "\n", m.textIn.View())
	var styleFooter = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#61CF5A")).Padding(0, 1)
	footer := fmt.Sprintf("\n%s to quit \t %s to mark complete \t %s to insert task \t %s to toggle table", styleFooter.Render("q"), styleFooter.Render("c"), styleFooter.Render("i"), styleFooter.Render("t"))
	line = append(line, footer)
	line = append(line, "Google chrome who?")
	str := lipgloss.JoinVertical(lipgloss.Left, line...)
	tv := tea.NewView(str)
	tv.AltScreen = true
	return tv
}
