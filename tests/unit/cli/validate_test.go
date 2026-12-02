package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/iflytek/agentbridge/cmd"
	"github.com/stretchr/testify/require"
)

func TestValidateDifyWorkflow(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantError bool
	}{
		{
			name: "valid workflow",
			input: `kind: app
version: 0.3.1
app: {name: example, mode: workflow}
workflow:
  graph:
    nodes:
      - {id: start, data: {type: start}}
      - {id: end, data: {type: end}}
    edges:
      - {source: start, target: end}
`,
		},
		{
			name: "missing name",
			input: `kind: app
version: 0.3.1
app: {mode: workflow}
workflow: {graph: {nodes: [{id: start, data: {type: start}}]}}
`,
			wantError: true,
		},
		{
			name: "missing graph nodes",
			input: `kind: app
version: 0.3.1
app: {name: example, mode: workflow}
workflow: {graph: {}}
`,
			wantError: true,
		},
		{
			name: "missing required top-level field",
			input: `version: 0.3.1
app: {name: example, mode: workflow}
workflow: {graph: {nodes: [{id: start, data: {type: start}}]}}
`,
			wantError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := filepath.Join(t.TempDir(), "workflow.yml")
			require.NoError(t, os.WriteFile(input, []byte(tc.input), 0600))

			command := cmd.NewValidateCmd()
			command.SetArgs([]string{"--from", "dify", "--input", input})
			command.SilenceUsage = true
			command.SilenceErrors = true
			err := command.Execute()

			if tc.wantError {
				require.EqualError(t, err, "validation failed")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
