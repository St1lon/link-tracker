package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errs"
)

func TestNewCommand_ValidCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  Command
	}{
		{
			name:  "valid start command",
			input: "/start",
			want:  CommandStart,
		},
		{
			name:  "valid help command",
			input: "/help",
			want:  CommandHelp,
		},
		{
			name:  "unknown command with slash",
			input: "/random",
			want:  Command("/random"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewCommand(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewCommand_InvalidCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantMsg string
	}{
		{
			name:    "empty string",
			input:   "",
			wantMsg: "команда не может быть пустой",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewCommand(tt.input)
			require.Error(t, err)

			var opErr pkgerrors.OperationalError
			require.ErrorAs(t, err, &opErr)
			assert.Equal(t, "NewCommand", opErr.GetOp())
			assert.Equal(t, tt.wantMsg, opErr.GetMsg())
		})
	}
}

func TestCommand_IsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cmd  Command
		want bool
	}{
		{
			name: "start command is valid",
			cmd:  CommandStart,
			want: true,
		},
		{
			name: "help command is valid",
			cmd:  CommandHelp,
			want: true,
		},
		{
			name: "random command is invalid",
			cmd:  Command("/random"),
			want: false,
		},
		{
			name: "unknown command is invalid",
			cmd:  Command("/unknown"),
			want: false,
		},
		{
			name: "empty command is invalid",
			cmd:  Command(""),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.cmd.IsValid(); got != tt.want {
				t.Errorf("Command.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCommand_Description(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cmd  Command
		want string
	}{
		{
			name: "start command description",
			cmd:  CommandStart,
			want: "Начало работы с ботом",
		},
		{
			name: "help command description",
			cmd:  CommandHelp,
			want: "Показать список доступных команд",
		},
		{
			name: "unknown command description",
			cmd:  Command("/unknown"),
			want: "Неизвестная команда. Воспользуйтесь /help, чтобы посмотреть список доступных команд.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.cmd.Description(); got != tt.want {
				t.Errorf("Command.Description() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCommand_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cmd  Command
		want string
	}{
		{
			name: "start command string",
			cmd:  CommandStart,
			want: "/start",
		},
		{
			name: "help command string",
			cmd:  CommandHelp,
			want: "/help",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.cmd.String(); got != tt.want {
				t.Errorf("Command.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetAllCommands(t *testing.T) {
	t.Parallel()

	commands := GetAllCommands()

	if len(commands) != 8 {
		t.Errorf("GetAllCommands() returned %d commands, want 8", len(commands))
	}

	hasStart := false
	hasHelp := false

	for _, cmd := range commands {
		if cmd == CommandStart {
			hasStart = true
		}
		if cmd == CommandHelp {
			hasHelp = true
		}
	}

	if !hasStart {
		t.Error("GetAllCommands() should include CommandStart")
	}

	if !hasHelp {
		t.Error("GetAllCommands() should include CommandHelp")
	}
}
