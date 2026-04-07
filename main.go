package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/lewismclean/aztui/cli/auth"
)

type model struct {
	cred     *azidentity.AzureCLICredential
	choices  []string
	cursor   int
	selected map[int]struct{}
}

func initalModel(cred *azidentity.AzureCLICredential) model {
	return model{
		cred: cred,
		// todo list
		choices: []string{"Buy carrots", "Buy celery", "Buy kohlrabi"},

		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// is it a key press
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "space", "enter":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	// header
	s := "what should we buy from the market?"

	for i, choice := range m.choices {
		// is the cursor pointing at the choice
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor
		}

		// is the choice selected
		checked := " " // not selected
		if _, ok := m.selected[i]; ok {
			checked = "x" // selected
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	s += "\nPress q to quit.\n"
	return tea.NewView(s)
}

func main() {
	cred, err := auth.Auth()
	if err != nil {
		fmt.Printf("failed to authenticate: %v", err)
		os.Exit(1)
	}
	p := tea.NewProgram(initalModel(cred))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there has been an error: %v", err)
		os.Exit(1)
	}
}
