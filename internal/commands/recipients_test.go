package commands

import "testing"

func TestRecipientsCreateWithoutUserEmailSendsNoEmail(t *testing.T) {
	req, _, err := runAgainstServer(t, `{"recipient":{"id":"r1"}}`,
		"recipients", "create", "--client", "c1", "--name", "Sam Smith", "--email", "sam@example.com")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if _, sent := req.Body["email"]; sent {
		t.Errorf("body = %v, want no acting email", req.Body)
	}
	if recipient, _ := req.Body["recipient"].(map[string]interface{}); recipient["email"] != "sam@example.com" {
		t.Errorf("recipient = %v, want sam@example.com", req.Body["recipient"])
	}
}
