package validation

import (
	"testing"
)

func TestIsValidNickname(t *testing.T) {
	type args struct {
		nickname string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid Nickname",
			args: args{nickname: "validNickname"},
			want: true,
		},
		{
			name: "Empty Nickname",
			args: args{nickname: ""},
			want: false,
		},
		{
			name: "Nickname with Spaces",
			args: args{nickname: "invalid nickname"},
			want: false,
		},
		{
			name: "Nickname with Special Characters",
			args: args{nickname: "invalid@nickname"},
			want: false,
		},
		{
			name: "Short Nickname",
			args: args{nickname: "a"},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidNickname(tt.args.nickname); got != tt.want {
				t.Errorf("IsValidNickname() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidName(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid Name",
			args: args{name: "John"},
			want: true,
		},
		{
			name: "Short Name",
			args: args{name: "Jo"},
			want: false,
		},
		{
			name: "Empty Name",
			args: args{name: ""},
			want: false,
		},
		{
			name: "Name with Numbers",
			args: args{name: "John123"},
			want: false,
		},
		{
			name: "Name with Special Characters",
			args: args{name: "John@Doe"},
			want: false,
		},
		{
			name: "Valid Name with Uppercase",
			args: args{name: "JaneDoe"},
			want: true,
		}, {
			name: "Valid Name with Space",
			args: args{name: "Jane Doe"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidName(tt.args.name); got != tt.want {
				t.Errorf("IsValidName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	type args struct {
		email string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid Email",
			args: args{email: "test@example.com"},
			want: true,
		},
		{
			name: "Invalid Email - Missing @",
			args: args{email: "testexample.com"},
			want: false,
		},
		{
			name: "Invalid Email - Missing Domain",
			args: args{email: "test@.com"},
			want: false,
		},
		{
			name: "Invalid Email - Multiple @",
			args: args{email: "test@@example.com"},
			want: false,
		},
		{
			name: "Invalid Email - Special Characters",
			args: args{email: "test@exa!mple.com"},
			want: false,
		},
		{
			name: "Empty Email",
			args: args{email: ""},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidEmail(tt.args.email); got != tt.want {
				t.Errorf("IsValidEmail() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidAge(t *testing.T) {
	type args struct {
		age string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid Age",
			args: args{age: "25"},
			want: true,
		},
		{
			name: "Negative Age",
			args: args{age: "-5"},
			want: false,
		},
		{
			name: "Zero Age",
			args: args{age: "0"},
			want: false,
		},
		{
			name: "Non-numeric Age",
			args: args{age: "twenty"},
			want: false,
		},
		{
			name: "Age with Decimal",
			args: args{age: "25.5"},
			want: false,
		},
		{
			name: "Empty Age",
			args: args{age: ""},
			want: false,
		},
		{
			name: "Age lower limit",
			args: args{age: "2"},
			want: false,
		},
		{
			name: "Age upper limit",
			args: args{age: "200"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidAge(tt.args.age); got != tt.want {
				t.Errorf("IsValidAge() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidPassword(t *testing.T) {
	type args struct {
		password string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Valid Password",
			args: args{password: "Valid1!8"},
			want: true,
		},
		{
			name: "Too Short",
			args: args{password: "Short1!"},
			want: false,
		},
		{
			name: "No Capital Letter",
			args: args{password: "invalidpassword1!"},
			want: false,
		},
		{
			name: "No Small Letter",
			args: args{password: "INVALIDPASSWORD1!"},
			want: false,
		},
		{
			name: "No Number",
			args: args{password: "InvalidPassword!"},
			want: false,
		},
		{
			name: "No Special Character",
			args: args{password: "InvalidPassword1"},
			want: false,
		},
		{
			name: "Too Long",
			args: args{password: "ThisPasswordIsWayTooLong1!"},
			want: false,
		},
		{
			name: "Empty Password",
			args: args{password: ""},
			want: false,
		},
		{
			name: "Password With Spaces",
			args: args{password: "aA123 4*a"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidPassword(tt.args.password); got != tt.want {
				t.Errorf("IsValidPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}
