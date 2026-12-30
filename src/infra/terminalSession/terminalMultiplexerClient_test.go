package terminalSessionInfra

import (
	"errors"
	"strings"
	"testing"

	"github.com/goinfinite/os/src/domain/valueObject"
	infraEnvs "github.com/goinfinite/os/src/infra/envs"
	tkInfra "github.com/goinfinite/tk/src/infra"
)

func TestParseSessionLine(t *testing.T) {
	testCases := []struct {
		name               string
		sessionLine        string
		expectedId         string
		expectedName       string
		expectedWorkingDir string
		expectedCommand    string
		expectedClients    uint16
		expectedErrMsg     string
	}{
		{
			name:               "ValidSessionLine",
			sessionLine:        "os-managed-0123456789abcdef|1700000000|2|/app|bash|opencode",
			expectedId:         "0123456789abcdef",
			expectedName:       "opencode",
			expectedWorkingDir: "/app",
			expectedCommand:    "bash",
			expectedClients:    2,
		},
		{
			name:               "UnnamedSessionLine",
			sessionLine:        "os-managed-0123456789abcdef|1700000000|2|/app|bash|",
			expectedId:         "0123456789abcdef",
			expectedWorkingDir: "/app",
			expectedCommand:    "bash",
			expectedClients:    2,
		},
		{
			name:           "TooFewParts",
			sessionLine:    "os-managed-0123456789abcdef|1700000000|0|/app|bash",
			expectedErrMsg: "InvalidSessionLine",
		},
		{
			name:           "MissingSessionNamePrefix",
			sessionLine:    "other-0123456789abcdef|1700000000|0|/app|bash|",
			expectedErrMsg: "NotATerminalSession",
		},
		{
			name:           "InvalidSessionId",
			sessionLine:    "os-managed-nothex|1700000000|0|/app|bash|",
			expectedErrMsg: "InvalidTerminalSessionId",
		},
		{
			name:           "InvalidCreatedAt",
			sessionLine:    "os-managed-0123456789abcdef|notanumber|0|/app|bash|",
			expectedErrMsg: "ParseSessionCreatedAtError",
		},
		{
			name:           "InvalidAttachedClients",
			sessionLine:    "os-managed-0123456789abcdef|1700000000|notanumber|/app|bash|",
			expectedErrMsg: "ParseAttachedClientsError",
		},
		{
			name:           "EmptyWorkingDir",
			sessionLine:    "os-managed-0123456789abcdef|1700000000|0||bash|",
			expectedErrMsg: "UnixAbsoluteFilePathValueMustNotBeEmpty",
		},
		{
			name:           "CommandTooShort",
			sessionLine:    "os-managed-0123456789abcdef|1700000000|0|/app|x|",
			expectedErrMsg: "UnixCommandTooShort",
		},
		{
			name:           "InvalidName",
			sessionLine:    "os-managed-0123456789abcdef|1700000000|0|/app|bash|bad|name",
			expectedErrMsg: "InvalidTerminalSessionName",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			client := &TerminalMultiplexerClient{}
			session, err := client.parseSessionLine(testCase.sessionLine)

			if testCase.expectedErrMsg != "" {
				if err == nil {
					t.Fatalf("Expected error containing '%s', got nil", testCase.expectedErrMsg)
				}
				if !strings.Contains(err.Error(), testCase.expectedErrMsg) {
					t.Fatalf(
						"Expected error containing '%s', got '%s'",
						testCase.expectedErrMsg, err.Error(),
					)
				}
				return
			}

			if err != nil {
				t.Fatalf("Expected no error, got '%s'", err.Error())
			}
			if session.Id.String() != testCase.expectedId {
				t.Errorf("Expected id '%s', got '%s'", testCase.expectedId, session.Id.String())
			}

			sessionName := ""
			if session.Name != nil {
				sessionName = session.Name.String()
			}
			if sessionName != testCase.expectedName {
				t.Errorf(
					"Expected name '%s', got '%s'",
					testCase.expectedName, sessionName,
				)
			}

			if session.WorkingDir.String() != testCase.expectedWorkingDir {
				t.Errorf(
					"Expected working dir '%s', got '%s'",
					testCase.expectedWorkingDir, session.WorkingDir.String(),
				)
			}
			if session.Command.String() != testCase.expectedCommand {
				t.Errorf(
					"Expected command '%s', got '%s'",
					testCase.expectedCommand, session.Command.String(),
				)
			}
			if session.AttachedClients != testCase.expectedClients {
				t.Errorf(
					"Expected %d attached clients, got %d",
					testCase.expectedClients, session.AttachedClients,
				)
			}
		})
	}
}

func TestIsServerAbsent(t *testing.T) {
	testCases := []struct {
		name           string
		multiplexerErr error
		expectedAbsent bool
	}{
		{
			name: "NoServerRunning",
			multiplexerErr: &tkInfra.ShellError{
				StdErr:   "no server running on /tmp/tmux-1000/default",
				ExitCode: 1,
			},
			expectedAbsent: true,
		},
		{
			name: "NoSessions",
			multiplexerErr: &tkInfra.ShellError{
				StdErr: "no sessions", ExitCode: 1,
			},
			expectedAbsent: true,
		},
		{
			name: "ErrorConnecting",
			multiplexerErr: &tkInfra.ShellError{
				StdErr:   "error connecting to /tmp/tmux-1000/default",
				ExitCode: 1,
			},
			expectedAbsent: true,
		},
		{
			name: "UnrelatedShellError",
			multiplexerErr: &tkInfra.ShellError{
				StdErr: "some other failure", ExitCode: 1,
			},
			expectedAbsent: false,
		},
		{
			name:           "NotAShellError",
			multiplexerErr: errors.New("SomeOtherError"),
			expectedAbsent: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			client := &TerminalMultiplexerClient{}
			isAbsent := client.isServerAbsent(testCase.multiplexerErr)
			if isAbsent != testCase.expectedAbsent {
				t.Errorf("Expected %t, got %t", testCase.expectedAbsent, isAbsent)
			}
		})
	}
}

func TestAccountShellEnvironment(t *testing.T) {
	accountUsername, err := valueObject.NewUsername("dev")
	if err != nil {
		t.Fatalf("NewUsernameFailed: %v", err)
	}

	inheritedVariables := map[string]string{
		"PRIMARY_VHOST": "test.example.com",
		"HOSTNAME":      "test-host",
		"container":     "podman",
		"PWD":           "/app",
		"SSH_AUTH_SOCK": "/tmp/ssh-agent.sock",
		"TZ":            "UTC",
		"LC_ALL":        "C.UTF-8",
		"LC_MESSAGES":   "C.UTF-8",
	}
	for variableName, variableValue := range inheritedVariables {
		t.Setenv(variableName, variableValue)
	}
	t.Setenv("HOME", "/root")
	t.Setenv("USER", "root")
	t.Setenv("PATH", "/root/bin")

	disallowedVariableNames := []string{
		"CUSTOM_SAFE",
		"DATABASE_URL",
		"HTTP_PROXY",
		"JWT_SECRET",
		"ACCOUNT_API_KEY_SECRET",
		"CUSTOM_TOKEN",
		"API_KEY",
		"DB_PASSWORD",
		"DB_PASSWD",
		"PGPASSWORD",
		"MYSQL_PWD",
		"REDISCLI_AUTH",
	}
	for _, variableName := range disallowedVariableNames {
		t.Setenv(variableName, "secret-value")
	}

	standardPath := "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
	testCases := []struct {
		name                string
		runAsUsername       valueObject.Username
		expectedEnvironment map[string]string
	}{
		{
			name:          "OwnUser",
			runAsUsername: accountUsername,
			expectedEnvironment: map[string]string{
				"HOME":            "/home/dev",
				"USER":            "dev",
				"PATH":            "/home/dev/.local/bin:" + standardPath,
				"MISE_DATA_DIR":   "/home/dev/.local/share/mise",
				"MISE_CONFIG_DIR": "/home/dev/.config/mise",
				"MISE_STATE_DIR":  "/home/dev/.local/state/mise",
				"MISE_CACHE_DIR":  "/home/dev/.cache/mise",
			},
		},
		{
			name:          "Nobody",
			runAsUsername: valueObject.UsernameNobody,
			expectedEnvironment: map[string]string{
				"HOME":            "/app",
				"USER":            "nobody",
				"PATH":            "/app/.local/bin:" + standardPath,
				"MISE_DATA_DIR":   infraEnvs.ToolchainDataDir,
				"MISE_CONFIG_DIR": infraEnvs.ToolchainDataDir + "/config",
				"MISE_STATE_DIR":  infraEnvs.ToolchainDataDir + "/state",
				"MISE_CACHE_DIR":  infraEnvs.ToolchainDataDir + "/cache",
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			client := &TerminalMultiplexerClient{
				accountUsername: accountUsername,
				runAsUsername:   testCase.runAsUsername,
			}

			environment := map[string]string{}
			for _, variable := range client.buildAccountShellEnvironment() {
				variableName, variableValue, _ := strings.Cut(variable, "=")
				environment[variableName] = variableValue
			}

			for variableName, expectedValue := range testCase.expectedEnvironment {
				if environment[variableName] != expectedValue {
					t.Errorf(
						"Expected %s=%s, got %s",
						variableName, expectedValue, environment[variableName],
					)
				}
			}

			for variableName, expectedValue := range inheritedVariables {
				if environment[variableName] != expectedValue {
					t.Errorf(
						"Expected inherited %s=%s, got %s",
						variableName, expectedValue, environment[variableName],
					)
				}
			}

			for _, variableName := range disallowedVariableNames {
				_, variableExists := environment[variableName]
				if variableExists {
					t.Errorf("Expected disallowed %s to be absent", variableName)
				}
			}
		})
	}
}

func TestTerminalMultiplexerSocketName(t *testing.T) {
	accountUsername, err := valueObject.NewUsername("root")
	if err != nil {
		t.Fatalf("NewUsernameFailed: %v", err)
	}

	ownUserClient, err := NewTerminalMultiplexerClient(accountUsername, accountUsername)
	if err != nil {
		t.Fatalf("NewTerminalMultiplexerClientFailed: %v", err)
	}
	if ownUserClient.tmuxSocketName != "" {
		t.Errorf("Expected default socket, got %s", ownUserClient.tmuxSocketName)
	}

	nobodyClient, err := NewTerminalMultiplexerClient(
		accountUsername, valueObject.UsernameNobody,
	)
	if err != nil {
		t.Fatalf("NewTerminalMultiplexerClientFailed: %v", err)
	}
	if nobodyClient.tmuxSocketName != "os-root-nobody" {
		t.Errorf("Expected os-root-nobody, got %s", nobodyClient.tmuxSocketName)
	}
}
