package validation

import (
	"testing"
)

func TestIsValidPostTitle(t *testing.T) {
	type args struct {
		title string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid title",
			args: args{title: "Hello World!"},
			want: true,
		},
		{
			name: "Empty title",
			args: args{title: ""},
			want: false,
		},
		{
			name: "Too long",
			args: args{title: "This title is definitely too long!"},
			want: false,
		},
		{
			name: "Only whitespace",
			args: args{title: "   "},
			want: false,
		},
		{
			name: "Valid with numbers",
			args: args{title: "Title 123"},
			want: true,
		},
		{
			name: "Invalid characters",
			args: args{title: "Title@#"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidPostTitle(tt.args.title); got != tt.want {
				t.Errorf("IsValidPostTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidPostContent(t *testing.T) {
	type args struct {
		content string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid content",
			args: args{content: "This is a valid post content."},
			want: true,
		},
		{
			name: "Empty content",
			args: args{content: ""},
			want: false,
		},
		{
			name: "Only whitespace",
			args: args{content: "   "},
			want: false,
		},
		{
			name: "Too long content",
			args: args{content: string(make([]byte, 501))}, // 501 characters
			want: false,
		},
		{
			name: "Valid ASCII content",
			args: args{content: "Valid content with ASCII characters!"},
			want: true,
		},
		{
			name: "tab is invalid",
			args: args{content: "Invalid content @#	"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidPostContent(tt.args.content); got != tt.want {
				t.Errorf("IsValidPostContent() = %v, want %v", got, tt.want)
			}
		})
	}
}
