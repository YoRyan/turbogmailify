package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/YoRyan/turbogmailify/internal/mocks"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func createTestSession(c *configImap) *session {
	// Make a handler and channel to receive mailbox status updates.
	var (
		mailboxUpdate = make(chan *imapclient.UnilateralDataMailbox)
		dataHandler   = &imapclient.UnilateralDataHandler{
			Mailbox: func(data *imapclient.UnilateralDataMailbox) {
				select {
				case mailboxUpdate <- data:
				default:
				}
			}}
	)

	// Open the connection.
	client, _ := imapclient.DialInsecure(c.Address, &imapclient.Options{UnilateralDataHandler: dataHandler})

	// Provide credentials.
	client.
		Login(c.Username, c.Password).
		Wait()

	fc := createForwardConfig(c)
	return &session{
		client, &fc, mailboxUpdate, 0, fc.createUidMap[struct{}](),
	}
}

func isFailureNotification(msg mocks.Message) bool {
	return strings.Contains(string(msg.Envelope), "Message Import Failure")
}

func TestConfigFromDefault(t *testing.T) {
	fc := createForwardConfig(&configImap{})

	{
		got := len(fc.folderToLabels)
		if got != 2 {
			t.Fatalf("len(FolderToLabels) = %d; want 2", got)
		}
	}
	{
		got := len(fc.folderToArchive)
		if got != 0 {
			t.Fatalf("len(FolderToArchive) = %d; want 0", got)
		}
	}
	{
		got := fc.folderToLabels["INBOX"]
		expected := []string{"INBOX"}
		if !slices.Equal(expected, got) {
			t.Fatalf("folderToLabels[INBOX] = %v; want %v", got, expected)
		}
	}
	{
		got := fc.folderToLabels["Junk"]
		expected := []string{"SPAM"}
		if !slices.Equal(expected, got) {
			t.Fatalf("folderToLabels[Junk] = %v; want %v", got, expected)
		}
	}
	{
		got := fc.folderOrderIdleLast
		expected := []string{"Junk", "INBOX"}
		if !slices.Equal(expected, got) {
			t.Fatalf("folderOrderIdleLast = %v; want %v", got, expected)
		}
	}
}

func TestConfigMissingIdleFolder(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){"Junk": {"SPAM"}, "INBOX": {"INBOX"}},
	})

	got := fc.folderOrderIdleLast
	expected := []string{"Junk", "INBOX"}
	if !slices.Equal(expected, got) {
		t.Fatalf("folderOrderIdleLast = %v; want %v", got, expected)
	}
}

func TestConfigExplicitIdleFolder(t *testing.T) {
	idleFolder := "CustomFolder"
	fc := createForwardConfig(&configImap{
		Folders:    map[string]([]string){"Junk": {"SPAM"}, "INBOX": {"INBOX"}, "CustomFolder": {"CustomLabel"}},
		IdleFolder: idleFolder,
	})

	got := slices.SortedFunc(slices.Values(fc.folderOrderIdleLast), func(a, b string) int {
		// Force the idle folder to the end.
		if a == idleFolder {
			return 1
		} else if b == idleFolder {
			return -1
		} else if a < b {
			return -1
		} else if a > b {
			return 1
		} else {
			return 0
		}
	})
	expected := []string{"INBOX", "Junk", "CustomFolder"}
	if !slices.Equal(expected, got) {
		t.Fatalf("folderOrderIdleLast = %v; want %v", got, expected)
	}
}

func TestConfigArchiveDefined(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"INBOX": "Archive",
			"Junk":  "ArchiveJunk",
		},
	})

	got := fc.folderToArchive
	expected := map[string]string{
		"INBOX": "Archive",
		"Junk":  "ArchiveJunk",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToArchive = %v; want %v", got, expected)
	}
}

func TestConfigArchiveDefinedWithDefaultFolders(t *testing.T) {
	fc := createForwardConfig(&configImap{
		ArchiveFolders: map[string]string{
			"INBOX": "Archive",
			"Junk":  "ArchiveJunk",
		},
	})

	got := fc.folderToArchive
	expected := map[string]string{
		"INBOX": "Archive",
		"Junk":  "ArchiveJunk",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToArchive = %v; want %v", got, expected)
	}
}

func TestConfigArchivePartial(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"INBOX": "Archive",
		},
	})

	got := fc.folderToArchive
	expected := map[string]string{
		"INBOX": "Archive",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToArchive = %v; want %v", got, expected)
	}
}

func TestConfigArchivePartialWithFallback(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"Junk": "ArchiveJunk",
			"*":    "Archive",
		},
	})

	got := fc.folderToArchive
	expected := map[string]string{
		"INBOX": "Archive",
		"Junk":  "ArchiveJunk",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToArchive = %v; want %v", got, expected)
	}
}

func TestConfigArchiveOnlyFallback(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"*": "Archive",
		},
	})

	got := fc.folderToArchive
	expected := map[string]string{
		"INBOX": "Archive",
		"Junk":  "Archive",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToArchive = %v; want %v", got, expected)
	}
}

func TestConfigFailedDefined(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		FailedFolders: map[string]string{
			"INBOX": "Failed",
			"Junk":  "FailedJunk",
		},
	})

	got := fc.folderToFailed
	expected := map[string]string{
		"INBOX": "Failed",
		"Junk":  "FailedJunk",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToFailed = %v; want %v", got, expected)
	}
}

func TestConfigFailedPartial(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		FailedFolders: map[string]string{
			"INBOX": "Failed",
		},
	})

	got := fc.folderToFailed
	expected := map[string]string{
		"INBOX": "Failed",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToFailed = %v; want %v", got, expected)
	}
}

func TestConfigFailedPartialWithFallback(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": {"INBOX"},
			"Junk":  {"SPAM"},
		},
		FailedFolders: map[string]string{
			"Junk": "FailedJunk",
			"*":    "Failed",
		},
	})

	got := fc.folderToFailed
	expected := map[string]string{
		"INBOX": "Failed",
		"Junk":  "FailedJunk",
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToFailed = %v; want %v", got, expected)
	}
}

func TestConfigNeverMarkSpam(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX":        {"INBOX"},
			"CustomFolder": {"INBOX"},
			"Junk":         {"SPAM"},
		},
		NeverMarkSpam: map[string]bool{
			"INBOX":        true,
			"CustomFolder": false,
		},
	})

	got := fc.folderToNeverMarkSpam
	expected := map[string]bool{
		"INBOX":        true,
		"Junk":         false,
		"CustomFolder": false,
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToNeverMarkSpam = %v; want %v", got, expected)
	}
}

func TestConfigNeverMarkSpamDefault(t *testing.T) {
	fc := createForwardConfig(&configImap{})

	got := fc.folderToNeverMarkSpam["Junk"]
	if !got {
		t.Fatalf("folderToNeverMarkSpam[Junk] = %v; want true", got)
	}
}

func TestConfigProcessForCalendar(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX":        {"INBOX"},
			"CustomFolder": {"INBOX"},
			"Junk":         {"SPAM"},
		},
		ProcessForCalendar: map[string]bool{
			"CustomFolder": true,
			"Junk":         false,
		},
	})

	got := fc.folderToProcessForCalendar
	expected := map[string]bool{
		"INBOX":        true,
		"Junk":         false,
		"CustomFolder": true,
	}
	if !maps.Equal(expected, got) {
		t.Fatalf("folderToProcessForCalendar = %v; want %v", got, expected)
	}
}

func TestConfigProcessForCalendarDefault(t *testing.T) {
	fc := createForwardConfig(&configImap{})

	got := fc.folderToProcessForCalendar["Junk"]
	if got {
		t.Fatalf("FolderToProcessForCalendar[Junk] = %v; want false", got)
	}
}

func TestDefaultForward(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	{
		got := len(inbox.Messages)
		if got != 1 {
			t.Fatalf("len(inbox.messages) = %d; want 1", got)
		}
	}

	msg := inbox.Messages[0]
	{
		got := string(msg.Envelope)
		if !strings.Contains(got, "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua.") {
			t.Fatalf("msg.envelope did not contain expected substring; got %s", got)
		}
	}
	{
		got := msg.Labels
		expected := []string{"INBOX"}
		if !slices.Equal(expected, got) {
			t.Fatalf("len(msg.Labels) = %v; want %v", got, expected)
		}
	}
}

func TestForwardWithLabels(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{
		Address: addr,
		Folders: map[string][]string{
			"INBOX": {"Label1", "Label2"},
		},
	}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	{
		got := len(inbox.Messages)
		if got != 1 {
			t.Fatalf("len(inbox.messages) = %d; want 1", got)
		}
	}

	msg := inbox.Messages[0]
	{
		got := slices.Sorted(slices.Values(msg.Labels))
		expected := []string{"Label1", "Label2"}
		if !slices.Equal(expected, got) {
			t.Fatalf("msg.Labels = %v; want %v", got, expected)
		}
	}
}

func TestForwardMultipleFolders(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX":        {2},
		"CustomFolder": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{
		Address: addr,
		Folders: map[string][]string{
			"INBOX":        {"INBOX"},
			"CustomFolder": {"CustomLabel"},
		},
	}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	got := make([]string, 0)
	for _, msg := range inbox.Messages {
		got = append(got, msg.Labels...)
	}
	slices.Sort(got)

	expected := []string{"CustomLabel", "INBOX"}
	if !slices.Equal(expected, got) {
		t.Fatalf("imported labels = %v; want %v", got, expected)
	}
}

func TestForwardSetsNeverMarkSpam(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{
		Address: addr,
		Folders: map[string][]string{
			"INBOX": {"INBOX"},
		},
		NeverMarkSpam: map[string]bool{
			"INBOX": true,
		},
	}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	{
		got := len(inbox.Messages)
		if got != 1 {
			t.Fatalf("len(inbox.Messages) = %d; want 1", got)
		}
	}

	{
		got := inbox.Messages[0].NeverMarkSpam
		if !got {
			t.Fatalf("Messages[0].NeverMarkSpam = %v; want true", got)
		}
	}
}

func TestForwardSetsProcessForCalendar(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{
		Address: addr,
		Folders: map[string][]string{
			"INBOX": {"INBOX"},
		},
		ProcessForCalendar: map[string]bool{
			"INBOX": false,
		},
	}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	{
		got := len(inbox.Messages)
		if got != 1 {
			t.Fatalf("len(inbox.Messages) = %d; want 1", got)
		}
	}

	{
		got := inbox.Messages[0].NeverMarkSpam
		if got {
			t.Fatalf("Messages[0].NeverMarkSpam = %v; want false", got)
		}
	}
}

func TestForwardImapCommands(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	{
		selects := make([]mocks.CommandSelect, 0)
		for _, cmd := range ts.Commands {
			switch v := cmd.(type) {
			case mocks.CommandSelect:
				selects = append(selects, v)
			}
		}

		{
			got := len(selects)
			if got < 2 {
				t.Fatalf("len(selects) = %d; want >=2", got)
			}
		}

		{
			got := make([]string, 0)
			for _, cmd := range selects {
				got = append(got, cmd.Mailbox)
			}
			slices.Sort(got)
			got = slices.Compact(got)

			expected := []string{"INBOX", "Junk"}
			if !slices.Equal(expected, got) {
				t.Fatalf("selected mailboxes = %v; want %v", got, expected)
			}
		}
	}

	if !slices.ContainsFunc(ts.Commands, func(cmd any) bool {
		switch cmd.(type) {
		case mocks.CommandExpunge:
			return true
		default:
			return false
		}
	}) {
		t.Fatalf("IMAP EXPUNGE was not called")
	}

	{
		fetches := make([]mocks.CommandFetch, 0)
		for _, cmd := range ts.Commands {
			switch v := cmd.(type) {
			case mocks.CommandFetch:
				fetches = append(fetches, v)
			}
		}

		{
			got := len(fetches)
			if got != 1 {
				t.Fatalf("len(fetches) = %d; want 1", got)
			}
		}

		fetch := fetches[0]
		{
			got := fetch.NumSet.String()
			if got != "1" {
				t.Fatalf("fetch.NumSet = %s; want 1", got)
			}
		}
	}

	{
		stores := make([]mocks.CommandStore, 0)
		for _, cmd := range ts.Commands {
			switch v := cmd.(type) {
			case mocks.CommandStore:
				stores = append(stores, v)
			}
		}

		{
			got := len(stores)
			if got != 1 {
				t.Fatalf("len(stores) = %d; want 1", got)
			}
		}

		store := stores[0]
		{
			got := store.NumSet.String()
			if got != "1" {
				t.Fatalf("store.NumSet = %s; want 1", got)
			}
		}

		if !slices.Contains(store.Flags.Flags, imap.FlagDeleted) {
			t.Fatalf("IMAP STORE missing the /Deleted flag")
		}

		if store.Flags.Op == imap.StoreFlagsDel {
			t.Fatalf("IMAP STORE does not set the /Deleted flag")
		}
	}
}

func TestForwardBatchesImapCommands(t *testing.T) {
	uids := make([]uint32, numMessagesBatch*2+1)
	for i := range uids {
		uids[i] = uint32(i + 1)
	}
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": uids,
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	got := make([]string, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandSelect:
			if v.Mailbox == "INBOX" {
				got = append(got, "SELECT")
			}
		case mocks.CommandFetch:
			got = append(got, "FETCH")
		case mocks.CommandStore:
			if slices.Contains(v.Flags.Flags, imap.FlagDeleted) {
				got = append(got, "STORE_"+v.NumSet.String())
			}
		}
	}

	expected := []string{"SELECT"}
	fetchBatch := slices.Repeat([]string{"FETCH"}, numMessagesBatch)
	expected = append(expected, fetchBatch...)
	expected = append(expected, fmt.Sprintf("STORE_%d:%d", 1, numMessagesBatch), "SELECT")
	expected = append(expected, fetchBatch...)
	expected = append(expected, fmt.Sprintf("STORE_%d:%d", numMessagesBatch+1, numMessagesBatch*2), "SELECT")
	expected = append(expected, "FETCH")
	expected = append(expected, fmt.Sprintf("STORE_%d", numMessagesBatch*2+1))

	if !slices.Equal(got, expected) {
		t.Fatalf("imap command log != %v; want %v", got, expected)
	}
}

func TestForwardArchiveUsesImapMove(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, ArchiveFolders: map[string]string{
		"INBOX": "Archive",
	}}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	moves := make([]mocks.CommandMove, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandMove:
			moves = append(moves, v)
		}
	}

	{
		got := len(moves)
		if got != 1 {
			t.Fatalf("len(moves) = %d; want 1", got)
		}
	}

	move := moves[0]
	{
		got := move.NumSet.String()
		if got != "1" {
			t.Fatalf("move.NumSet = %s; want 1", got)
		}
	}
	{
		got := move.Dest
		if got != "Archive" {
			t.Fatalf("move.Dest = %s; want Archive", got)
		}
	}

	{
		got := ts.Messages["INBOX"]
		expected := []uint32{}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[INBOX] = %v; want %v", got, expected)
		}
	}
	{
		got := ts.Messages["Archive"]
		expected := []uint32{1}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[Archive] = %v; want %v", got, expected)
		}
	}
}

func TestForwardArchiveUsesImapCopy(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr, ArchiveFolders: map[string]string{
		"INBOX": "Archive",
	}}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	copies := make([]mocks.CommandCopy, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandCopy:
			copies = append(copies, v)
		}
	}

	{
		got := len(copies)
		if got != 1 {
			t.Fatalf("len(copies) = %d; want 1", got)
		}
	}

	copy := copies[0]
	{
		got := copy.NumSet.String()
		if got != "1" {
			t.Fatalf("copy.NumSet = %s; want 1", got)
		}
	}
	{
		got := copy.Dest
		if got != "Archive" {
			t.Fatalf("copy.Dest = %s; want Archive", got)
		}
	}
}

func TestForwardArchivesBatchOneMove(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1, 2, 3},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, ArchiveFolders: map[string]string{
		"INBOX": "Archive",
	}}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	moves := make([]mocks.CommandMove, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandMove:
			moves = append(moves, v)
		}
	}

	{
		got := len(moves)
		if got != 1 {
			t.Fatalf("len(moves) = %d; want 1", got)
		}
	}

	move := moves[0]
	{
		got := move.NumSet.String()
		if got != "1:3" {
			t.Fatalf("move.NumSet = %s; want 1:3", got)
		}
	}
	{
		got := move.Dest
		if got != "Archive" {
			t.Fatalf("move.Dest = %s; want Archive", got)
		}
	}

	{
		got := ts.Messages["INBOX"]
		expected := []uint32{}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[INBOX] = %v; want %v", got, expected)
		}
	}
	{
		got := slices.Sorted(slices.Values(ts.Messages["Archive"]))
		expected := []uint32{1, 2, 3}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[Archive] = %v; want %v", got, expected)
		}
	}
}

func TestForwardArchivesBatchOneCopy(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1, 2, 3},
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr, ArchiveFolders: map[string]string{
		"INBOX": "Archive",
	}}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	copies := make([]mocks.CommandCopy, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandCopy:
			copies = append(copies, v)
		}
	}

	{
		got := len(copies)
		if got != 1 {
			t.Fatalf("len(copies) = %d; want 1", got)
		}
	}

	copy := copies[0]
	{
		got := copy.NumSet.String()
		if got != "1:3" {
			t.Fatalf("copy.NumSet = %s; want 1:3", got)
		}
	}
	{
		got := copy.Dest
		if got != "Archive" {
			t.Fatalf("copy.Dest = %s; want Archive", got)
		}
	}

	{
		got := ts.Messages["INBOX"]
		expected := []uint32{}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[INBOX] = %v; want %v", got, expected)
		}
	}
	{
		got := slices.Sorted(slices.Values(ts.Messages["Archive"]))
		expected := []uint32{4, 5, 6} // fresh UID's because we used COPY
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[Archive] = %v; want %v", got, expected)
		}
	}
}

func TestForwardRetriesMessage(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrRetryable,
	}

	// This should import the message both times.
	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	var (
		selects = make([]mocks.CommandSelect, 0)
		fetches = make([]mocks.CommandFetch, 0)
	)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandSelect:
			selects = append(selects, v)
		case mocks.CommandFetch:
			fetches = append(fetches, v)
		}
	}

	{
		got := len(selects)
		if got != 2 {
			t.Fatalf("len(selects) = %d; want 2", got)
		}
	}
	{
		got := len(fetches)
		if got != 2 {
			t.Fatalf("len(fetches) = %d; want 2", got)
		}
	}
	{
		got := len(inbox.Messages)
		if got != 2 {
			t.Fatalf("len(inbox.Messages) = %d; want 2", got)
		}
	}
}

func TestForwardAttemptsMessagesOncePerRun(t *testing.T) {
	// Stuff the IMAP inbox with more than numMessagesBatch messages, the first
	// numMessagesBatch of which will fail to import.
	n := numMessagesBatch + 2

	uids := make([]uint32, n)
	for i := range uids {
		uids[i] = uint32(i + 1)
	}
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": uids,
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrRetryable,
		Times:   numMessagesBatch,
	}

	// This should attempt every message once and import the ones at the end.
	if _, err := session.forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	{
		got := len(inbox.Messages)
		if got != n {
			t.Fatalf("len(inbox.Messages) = %d; want %d", got, n)
		}
	}
	{
		got := ts.Messages["INBOX"]
		expected := uids[:numMessagesBatch]
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[INBOX] = %v; want %v", got, expected)
		}
	}
}

func TestForwardMovesFailedMessage(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}, FailedFolders: map[string]string{
		"INBOX": "Failed",
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrNonRetryable,
	}

	// This should import the message only once.
	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	var (
		selects = make([]mocks.CommandSelect, 0)
		fetches = make([]mocks.CommandFetch, 0)
		moves   = make([]mocks.CommandMove, 0)
	)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandSelect:
			selects = append(selects, v)
		case mocks.CommandFetch:
			fetches = append(fetches, v)
		case mocks.CommandMove:
			moves = append(moves, v)
		}
	}

	{
		got := len(selects)
		if got != 2 {
			t.Fatalf("len(selects) = %d; want 2", got)
		}
	}
	{
		got := len(fetches)
		if got != 1 {
			t.Fatalf("len(fetches) = %d; want 1", got)
		}
	}
	{
		got := len(moves)
		if got != 1 {
			t.Fatalf("len(moves) = %d; want 1", got)
		}
	}
	{
		got := len(inbox.Messages)
		if got != 2 {
			t.Fatalf("len(inbox.Messages) = %d; want 2", got)
		}
	}
	{
		got := ts.Messages["INBOX"]
		expected := []uint32{}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[INBOX] = %v; want %v", got, expected)
		}
	}
	{
		got := ts.Messages["Failed"]
		expected := []uint32{1}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[Failed] = %v; want %v", got, expected)
		}
	}
	{
		got := isFailureNotification(inbox.Messages[1])
		if !got {
			t.Fatal("inbox.Messages[1] does not appear to be a Turbogmailify failure notification")
		}
	}
}

func TestForwardSkipsFailedMessage(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrNonRetryable,
	}

	// This should import the message only once.
	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	var (
		selects = make([]mocks.CommandSelect, 0)
		fetches = make([]mocks.CommandFetch, 0)
	)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandSelect:
			selects = append(selects, v)
		case mocks.CommandFetch:
			fetches = append(fetches, v)
		}
	}

	{
		got := len(selects)
		if got != 2 {
			t.Fatalf("len(selects) = %d; want 2", got)
		}
	}
	{
		got := len(fetches)
		if got != 2 {
			t.Fatalf("len(fetches) = %d; want 2", got)
		}
	}
	{
		got := len(inbox.Messages)
		if got != 2 {
			t.Fatalf("len(inbox.Messages) = %d; want 2", got)
		}
	}
	{
		got := isFailureNotification(inbox.Messages[1])
		if !got {
			t.Fatal("inbox.Messages[1] does not appear to be a Turbogmailify failure notification")
		}
	}
}

func TestForwardFailsBatchOneMove(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": {1, 2, 3},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}, FailedFolders: map[string]string{
		"INBOX": "Failed",
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrNonRetryable,
	}

	// This should import the message only once.
	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	moves := make([]mocks.CommandMove, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandMove:
			moves = append(moves, v)
		}
	}

	{
		got := len(moves)
		if got != 1 {
			t.Fatalf("len(moves) = %d; want 1", got)
		}
	}

	move := moves[0]
	{
		got := move.NumSet.String()
		if got != "1:3" {
			t.Fatalf("move.NumSet = %s; want 1:3", got)
		}
	}
	{
		got := move.Dest
		if got != "Failed" {
			t.Fatalf("move.Dest = %s; want Failed", got)
		}
	}

	{
		got := ts.Messages["INBOX"]
		expected := []uint32{}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[INBOX] = %v; want %v", got, expected)
		}
	}
	{
		got := slices.Sorted(slices.Values(ts.Messages["Failed"]))
		expected := []uint32{1, 2, 3}
		if !slices.Equal(expected, got) {
			t.Fatalf("ts.Messages[Failed] = %v; want %v", got, expected)
		}
	}
}

func TestForwardSkipsEntireBatch(t *testing.T) {
	// Stuff the IMAP inbox with numMessageBatch messages.
	uids := make([]uint32, numMessagesBatch)
	for i := range uids {
		uids[i] = uint32(i + 1)
	}
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": uids,
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrNonRetryable,
	}

	// Attempt two runs. This should result in a mock Gmail mailbox of length
	// numMessagesBatch*2 (the submitted messages plus an equal number of
	// failure notifications). The second run should be a noop.
	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	{
		got := len(inbox.Messages)
		expected := numMessagesBatch * 2
		if got != expected {
			t.Fatalf("let(inbox.Messages) = %d; want %d", got, expected)
		}
	}
	{
		got := 0
		for _, msg := range inbox.Messages {
			if isFailureNotification(msg) {
				got++
			}
		}
		expected := numMessagesBatch
		if got != expected {
			t.Fatalf("inbox.Messages contains %d failure notifications; want %d", got, expected)
		}
	}

	// Adding another message to the IMAP inbox should result in two more
	// imports (submitted message plus failure). The idea is that this should
	// work even though we are leaving greater than numMessagesBatch messages
	// permanently in the IMAP inbox.
	ts.Messages["INBOX"] = append(ts.Messages["INBOX"], numMessagesBatch+1+1)

	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	{
		got := len(inbox.Messages)
		expected := (numMessagesBatch + 1) * 2
		if got != expected {
			t.Fatalf("let(inbox.Messages) = %d; want %d", got, expected)
		}
	}
	{
		got := 0
		for _, msg := range inbox.Messages {
			if isFailureNotification(msg) {
				got++
			}
		}
		expected := numMessagesBatch + 1
		if got != expected {
			t.Fatalf("inbox.Messages contains %d failure notifications; want %d", got, expected)
		}
	}
}

func TestForwardSkipsMultipleBatches(t *testing.T) {
	n := numMessagesBatch*3 + 1

	uids := make([]uint32, n)
	for i := range uids {
		uids[i] = uint32(i + 1)
	}
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": uids,
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": {"INBOX"},
	}}
	session := createTestSession(config)
	inbox := &mocks.ErrorInbox{
		Returns: mocks.ErrNonRetryable,
	}

	// Attempt two runs. This should result in a mock Gmail mailbox of length
	// n*2 (the submitted messages plus an equal number of failure notifications).
	// The second run should be a noop.
	for range 2 {
		if _, err := session.forwardForServer(inbox); err != nil {
			t.Fatalf("Error executing forwardForServer: %v", err)
		}
	}

	{
		got := len(inbox.Messages)
		expected := n * 2
		if got != expected {
			t.Fatalf("let(inbox.Messages) = %d; want %d", got, expected)
		}
	}
	{
		got := 0
		for _, msg := range inbox.Messages {
			if isFailureNotification(msg) {
				got++
			}
		}
		expected := n
		if got != expected {
			t.Fatalf("inbox.Messages contains %d failure notifications; want %d", got, expected)
		}
	}
}

func TestFolderSelectOrderMatchesConfig(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX":        {1},
		"Junk":         {2},
		"CustomFolder": {3},
	}, false)
	defer ts.CloseServer()

	config := &configImap{
		Address:    addr,
		IdleFolder: "INBOX",
	}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	got := make([]string, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandSelect:
			got = append(got, v.Mailbox)
		}
	}
	got = slices.Compact(got)

	expected := createForwardConfig(config).folderOrderIdleLast
	if !slices.Equal(expected, got) {
		t.Fatalf("selected folders = %v; want %v", got, expected)
	}
}

func TestIdleFolderSelectIsLast(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX":        {1},
		"Junk":         {2},
		"CustomFolder": {3},
	}, false)
	defer ts.CloseServer()

	config := &configImap{
		Address:    addr,
		IdleFolder: "INBOX",
	}
	inbox := &mocks.MockInbox{}
	if _, err := createTestSession(config).forwardForServer(inbox); err != nil {
		t.Fatalf("Error executing forwardForServer: %v", err)
	}

	mailboxes := make([]string, 0)
	for _, cmd := range ts.Commands {
		switch v := cmd.(type) {
		case mocks.CommandSelect:
			mailboxes = append(mailboxes, v.Mailbox)
		}
	}

	got := mailboxes[len(mailboxes)-1]
	if got != config.IdleFolder {
		t.Fatalf("last mailbox = %s; want %s", got, config.IdleFolder)
	}
}

func TestConnectTlsCompat(t *testing.T) {
	// Record what the client offers, and then abort the handshake.
	connect := func(tlsCompat bool) *tls.ClientHelloInfo {
		hellos := make(chan *tls.ClientHelloInfo, 1)
		listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
			GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
				hellos <- hello
				return nil, errors.New("handshake aborted by test")
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		go func() {
			if conn, err := listener.Accept(); err == nil {
				conn.(*tls.Conn).Handshake()
				conn.Close()
			}
		}()

		c := &configImap{Address: listener.Addr().String(), TlsCompat: tlsCompat}
		fc := createForwardConfig(c)
		if _, err := connectSession(c, &fc, nil); err == nil {
			t.Fatal("connectSession() succeeded; want handshake error")
		}
		return <-hellos
	}

	{
		got := connect(false).SupportedVersions
		if !slices.Contains(got, tls.VersionTLS13) {
			t.Fatalf("default SupportedVersions = %x; want TLS 1.3 included", got)
		}
	}
	{
		hello := connect(true)
		if got, expected := hello.SupportedVersions, []uint16{tls.VersionTLS12}; !slices.Equal(expected, got) {
			t.Fatalf("TlsCompat SupportedVersions = %x; want %x", got, expected)
		}
		// Go decides on the order, so compare the contents only.
		got, expected := slices.Sorted(slices.Values(hello.CipherSuites)), slices.Sorted(slices.Values(tlsCompatConfig().CipherSuites))
		if !slices.Equal(expected, got) {
			t.Fatalf("TlsCompat CipherSuites = %x; want %x", got, expected)
		}
	}
}
