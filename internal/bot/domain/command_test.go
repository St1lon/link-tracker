package domain

import (
	"testing"

	pkgerrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/errors"
)

func TestNewCommand_ValidCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    Command
		wantErr bool
	}{
		{
			name:    "valid start command",
			input:   "/start",
			want:    CommandStart,
			wantErr: false,
		},
		{
			name:    "valid help command",
			input:   "/help",
			want:    CommandHelp,
			wantErr: false,
		},
		{
			name:    "unknown command with slash",
			input:   "/random",
			want:    Command("/random"),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewCommand(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewCommand() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("NewCommand() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewCommand_InvalidCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewCommand(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewCommand() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil {
				if customErr, ok := err.(pkgerrors.OperationalError); ok {
					if customErr.GetOp() != "NewCommand" {
						t.Errorf("Expected operation 'NewCommand', got '%s'", customErr.GetOp())
					}
				}
			}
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

	if len(commands) != 6 {
		t.Errorf("GetAllCommands() returned %d commands, want 6", len(commands))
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
