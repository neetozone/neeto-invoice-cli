package commands

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestTimeEntriesHasDeleteAndUpdate(t *testing.T) {
	want := map[string]bool{"delete": false, "update": false}
	for _, c := range timeEntriesCmd.Commands() {
		if _, ok := want[c.Name()]; ok {
			want[c.Name()] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("time-entries subcommand %q not registered", name)
		}
	}
}

func TestTimeEntriesFlags(t *testing.T) {
	if timeEntriesCreateCmd.Flags().Lookup("hours") == nil {
		t.Fatal("hours flag missing on create")
	}
	if timeEntriesCreateCmd.Flags().Lookup("is-override") == nil {
		t.Error("is-override flag missing on create")
	}
	if timeEntriesListCmd.Flags().Lookup("user-email") == nil {
		t.Error("user-email flag missing on list")
	}
	if timeEntriesUpdateCmd.Flags().Lookup("notes") == nil {
		t.Error("notes flag missing on update")
	}
}

func TestTimeEntriesCreateWithoutUserEmailSendsNoEmail(t *testing.T) {
	req, _, err := runAgainstServer(t, `{"time_entry":{"id":"te1"}}`,
		"time-entries", "create", "--client", "c1", "--project", "p1", "--task-id", "task1",
		"--recorded-on", "2026-12-01", "--hours", "2")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if _, sent := req.Body["email"]; sent || req.Body["task_id"] != "task1" {
		t.Errorf("body = %v, want task_id task1 and no email", req.Body)
	}
}

func TestTimeEntriesUpdateWithoutUserEmailSendsNoEmail(t *testing.T) {
	req, _, err := runAgainstServer(t, `{"time_entry":{"id":"te1"}}`, "time-entries", "update", "te1", "--notes", "Updated")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if _, sent := req.Body["email"]; sent || req.Body["notes"] != "Updated" {
		t.Errorf("body = %v, want notes Updated and no email", req.Body)
	}
}

func TestTimeEntriesDeleteWithoutUserEmailSendsNoEmail(t *testing.T) {
	req, _, err := runAgainstServer(t, `{}`, "time-entries", "delete", "te1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if req.Method != "DELETE" || req.Query.Has("email") {
		t.Errorf("request = %s %v, want DELETE without email", req.Method, req.Query)
	}
}

func TestTimeEntriesListTaskIDFlagIsOptional(t *testing.T) {
	flag := timeEntriesListCmd.Flags().Lookup("task-id")
	if flag == nil {
		t.Fatal("task-id flag missing on list")
	}
	if _, ok := flag.Annotations[cobra.BashCompOneRequiredFlag]; ok {
		t.Error("task-id flag should not be required on list")
	}
}

func parseListFlags(t *testing.T, args []string) *cobra.Command {
	t.Helper()

	if err := timeEntriesListCmd.ParseFlags(args); err != nil {
		t.Fatalf("ParseFlags() error = %v", err)
	}
	t.Cleanup(func() {
		for _, name := range []string{"client", "project", "start-date", "end-date", "user-email", "task-id"} {
			_ = timeEntriesListCmd.Flags().Set(name, "")
			timeEntriesListCmd.Flags().Lookup(name).Changed = false
		}
	})

	return timeEntriesListCmd
}

func TestTimeEntriesListParamsSendsTaskID(t *testing.T) {
	cmd := parseListFlags(t, []string{"--client", "c1", "--project", "p1", "--task-id", "task-123"})

	params := timeEntriesListParams(cmd)
	if got := params.Get("task_id"); got != "task-123" {
		t.Errorf("task_id = %q, want task-123", got)
	}
}

func TestTimeEntriesListParamsOmitsTaskIDWhenUnset(t *testing.T) {
	cmd := parseListFlags(t, []string{"--client", "c1", "--project", "p1"})

	params := timeEntriesListParams(cmd)
	if params.Has("task_id") {
		t.Error("task_id should be omitted when not provided")
	}
}

func TestTimeEntryDeleteParamsSendsEmail(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("user-email", "", "")
	if err := cmd.ParseFlags([]string{"--user-email", "sam@example.com"}); err != nil {
		t.Fatalf("ParseFlags() error = %v", err)
	}

	params := timeEntryDeleteParams(cmd)
	if got := params.Get("email"); got != "sam@example.com" {
		t.Errorf("email = %q, want sam@example.com", got)
	}
	if got := params.Encode(); got != "email=sam%40example.com" {
		t.Errorf("query = %q, want email=sam%%40example.com", got)
	}
}

func newTestCreateCmd() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.Flags().String("client", "", "")
	cmd.Flags().String("project", "", "")
	cmd.Flags().String("task-id", "", "")
	cmd.Flags().String("user-email", "", "")
	cmd.Flags().String("recorded-on", "", "")
	cmd.Flags().Float64("hours", 0, "")
	cmd.Flags().String("notes", "", "")
	cmd.Flags().Bool("is-override", false, "")
	return cmd
}

func TestTimeEntryCreateBodyOmitsHoursAndOverrideWhenUnset(t *testing.T) {
	cmd := newTestCreateCmd()
	_ = cmd.ParseFlags([]string{"--client", "c1", "--project", "p1", "--task-id", "t1", "--user-email", "a@b.com", "--recorded-on", "2026-06-15"})

	body := timeEntryCreateBody(cmd)
	if _, ok := body["hours"]; ok {
		t.Error("hours should be omitted when not provided")
	}
	if _, ok := body["is_override"]; ok {
		t.Error("is_override should be omitted when not set")
	}
	if body["client_id"] != "c1" {
		t.Errorf("client_id = %v, want c1", body["client_id"])
	}
}

func TestTimeEntryCreateBodyIncludesExplicitZeroHoursAndOverride(t *testing.T) {
	cmd := newTestCreateCmd()
	_ = cmd.ParseFlags([]string{"--hours", "0", "--is-override"})

	body := timeEntryCreateBody(cmd)
	if body["hours"] != 0.0 {
		t.Errorf("hours = %v, want 0", body["hours"])
	}
	if body["is_override"] != true {
		t.Error("is_override should be true when flag is set")
	}
}

func TestTimeEntryUpdateBodyOnlyIncludesChangedFields(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("notes", "", "")
	cmd.Flags().Float64("hours", 0, "")
	cmd.Flags().String("recorded-on", "", "")
	cmd.Flags().Bool("is-override", false, "")
	cmd.Flags().String("user-email", "", "")
	_ = cmd.ParseFlags([]string{"--notes", "updated"})

	body := timeEntryUpdateBody(cmd)
	if body["notes"] != "updated" {
		t.Errorf("notes = %v, want updated", body["notes"])
	}
	if _, ok := body["hours"]; ok {
		t.Error("hours should be omitted when not changed")
	}
}

func TestTimeEntriesUpdateSendsTaskID(t *testing.T) {
	req, _, err := runAgainstServer(t, `{"time_entry":{"id":"te1"}}`,
		"time-entries", "update", "te1", "--task-id", "task2", "--user-email", "sam@example.com")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if req.Method != "PUT" || req.Body["task_id"] != "task2" || req.Body["email"] != "sam@example.com" {
		t.Errorf("request = %s %v, want PUT with task_id task2 and email", req.Method, req.Body)
	}
}
