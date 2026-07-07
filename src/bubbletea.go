package src

//
// import (
// 	"strconv"
// 	"time"
//
// 	"charm.land/bubbles/v2/textinput"
// 	tea "charm.land/bubbletea/v2"
// 	"charm.land/lipgloss/v2"
// )
//
// func Bubbletea() {
// 	p := tea.NewProgram(initModel())
// 	_, err := p.Run()
// 	if err != nil {
// 		panic(err)
// 	}
// }
//
// type taskT struct {
// 	name        string
// 	createdAt   string
// 	completedAt string
// 	completed   bool
// }
//
// type model struct {
// 	tasks  []taskT
// 	cursor int
// 	textIn textinput.Model
// }
//
// func initModel() model {
// 	now := time.Now().Local().String()
// 	textIn := textinput.New()
// 	textIn.Placeholder = "type your new task"
// 	textIn.SetWidth(50)
// 	return model{
// 		tasks:  []taskT{{name: "hello world", createdAt: now}, {name: "take rest", createdAt: now}},
// 		textIn: textIn,
// 	}
// }
//
// func (m model) Init() tea.Cmd {
// 	return nil
// }
//
// func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
// 	val, ok := msg.(tea.KeyMsg)
// 	if ok {
// 		key := val.String()
// 		if key == "esc" {
// 			m.cursor = -1
// 			m.textIn.Reset()
// 			m.textIn.Blur()
// 			return m, nil
// 		}
// 		if key == "ctrl+c" {
// 			return m, tea.Quit
// 		}
// 		if m.textIn.Focused() == false {
// 			if key == "q" || key == "ctrl+c" {
// 				return m, tea.Quit
// 			}
// 			if key == "down" || key == "j" {
// 				if m.cursor < len(m.tasks)-1 {
// 					m.cursor = m.cursor + 1
// 					return m, nil
// 				}
// 			}
// 			if key == "up" || key == "k" {
// 				if m.cursor > 0 {
// 					m.cursor = m.cursor - 1
// 					return m, nil
// 				}
// 			}
// 			if key == "c" {
// 				if m.cursor != -1 {
// 					m.tasks[m.cursor].completed = true
// 					m.tasks[m.cursor].completedAt = time.Now().Local().String()
// 					return m, nil
// 				}
// 			}
// 			if key == "i" {
// 				m.textIn.Focus()
// 				return m, nil
// 			}
// 		}
// 		if key == "enter" {
// 			textVal := m.textIn.Value()
// 			if textVal != "" {
// 				newTask := taskT{
// 					name:      textVal,
// 					createdAt: time.Now().Local().String(),
// 				}
// 				m.tasks = append(m.tasks, newTask)
// 				m.textIn.Reset()
// 				m.textIn.Blur()
// 				return m, nil
// 			}
// 		}
// 		var cmd tea.Cmd
// 		m.textIn, cmd = m.textIn.Update(msg)
// 		return m, cmd
// 	}
// 	return m, nil
// }
//
// func (m model) View() tea.View {
// 	line := []string{}
// 	line = append(line, "welcome to todo list\n")
// 	for i, val := range m.tasks {
// 		if m.cursor == i {
// 			c := "--> " + val.name + "\t completed " + strconv.FormatBool(val.completed) + "\tcreated at " + val.createdAt + "\t completed at " + val.completedAt
// 			line = append(line, c)
// 		} else {
// 			c := val.name + "\t completed " + strconv.FormatBool(val.completed) + "\tcreated at " + val.createdAt + "\t completed at " + val.completedAt
// 			line = append(line, c)
// 		}
// 	}
// 	line = append(line, "\n", m.textIn.View())
// 	line = append(line, "\nq to quit \t c to mark complete \t i to insert task")
// 	line = append(line, "Google chrome who?")
// 	str := lipgloss.JoinVertical(lipgloss.Left, line...)
// 	tv := tea.NewView(str)
// 	tv.AltScreen = true
// 	return tv
// }
