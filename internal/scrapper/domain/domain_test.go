package domain

import (
	"testing"
)

func TestNewURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "valid github https", url: "https://github.com/user/repo", wantErr: false},
		{name: "valid github http", url: "http://github.com", wantErr: false},
		{name: "valid stackoverflow", url: "https://stackoverflow.com/questions/123", wantErr: false},
		{name: "valid stackexchange", url: "https://unix.stackexchange.com/q/456", wantErr: false},
		{name: "url with spaces trimmed", url: "   https://github.com   ", wantErr: false},

		{name: "empty url", url: "", wantErr: true},
		{name: "only spaces", url: "   ", wantErr: true},
		{name: "invalid url format", url: "ht!tp://invalid", wantErr: true},
		{name: "missing scheme", url: "github.com", wantErr: true},
		{name: "wrong scheme ftp", url: "ftp://github.com", wantErr: true},
		{name: "missing host", url: "http://", wantErr: true},
		{name: "unsupported domain google", url: "https://google.com", wantErr: true},
		{name: "unsupported domain example", url: "https://example.com", wantErr: true},
		{name: "numeric only", url: "12345", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewURL(%q) error = %v, wantErr %v", tt.url, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got == "" {
				t.Errorf("NewURL(%q) returned empty URL", tt.url)
			}
		})
	}
}

func TestURL_IsGitHub(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  URL
		want bool
	}{
		{name: "github url", url: URL("https://github.com/user/repo"), want: true},
		{name: "github uppercase", url: URL("https://GitHub.COM/user/repo"), want: true},
		{name: "stackoverflow url", url: URL("https://stackoverflow.com"), want: false},
		{name: "empty url", url: URL(""), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.url.IsGitHub(); got != tt.want {
				t.Errorf("URL.IsGitHub() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestURL_IsStackOverflow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  URL
		want bool
	}{
		{name: "stackoverflow url", url: URL("https://stackoverflow.com/q/123"), want: true},
		{name: "stackexchange url", url: URL("https://unix.stackexchange.com/q/456"), want: true},
		{name: "stackoverflow uppercase", url: URL("https://StackOverflow.COM"), want: true},
		{name: "github url", url: URL("https://github.com"), want: false},
		{name: "empty url", url: URL(""), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.url.IsStackOverflow(); got != tt.want {
				t.Errorf("URL.IsStackOverflow() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestURL_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  URL
		want string
	}{
		{name: "github url", url: URL("https://github.com/user/repo"), want: "https://github.com/user/repo"},
		{name: "stackoverflow url", url: URL("https://stackoverflow.com/q/123"), want: "https://stackoverflow.com/q/123"},
		{name: "empty url", url: URL(""), want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.url.String(); got != tt.want {
				t.Errorf("URL.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
