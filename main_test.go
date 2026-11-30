package main

import (
	"fmt"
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
		Folders: map[string]([]string){"Junk": []string{"SPAM"}, "INBOX": []string{"INBOX"}},
	})

	got := len(fc.folderOrderIdleLast)
	if got != 2 {
		t.Fatalf("len(FolderOrderIdleLast) = %d; want 2", got)
	}

	folders := make(map[string]struct{})
	for _, f := range fc.folderOrderIdleLast {
		folders[f] = struct{}{}
	}
	if _, ok := folders["INBOX"]; !ok {
		t.Fatalf("FolderOrderIdleLast does not contain %s", "INBOX")
	}
	if _, ok := folders["Junk"]; !ok {
		t.Fatalf("FolderOrderIdleLast does not contain %s", "Junk")
	}
}

func TestConfigExplicitIdleFolder(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders:    map[string]([]string){"Junk": []string{"SPAM"}, "INBOX": []string{"INBOX"}, "CustomFolder": []string{"CustomLabel"}},
		IdleFolder: "CustomFolder",
	})

	{
		got := len(fc.folderOrderIdleLast)
		if got != 3 {
			t.Fatalf("len(FolderOrderIdleLast) = %d; want 3", got)
		}
	}

	folders := make(map[string]struct{})
	for _, f := range fc.folderOrderIdleLast {
		folders[f] = struct{}{}
	}
	if _, ok := folders["INBOX"]; !ok {
		t.Fatalf("FolderOrderIdleLast does not contain %s", "INBOX")
	}
	if _, ok := folders["Junk"]; !ok {
		t.Fatalf("FolderOrderIdleLast does not contain %s", "Junk")
	}

	{
		got := fc.folderOrderIdleLast[len(fc.folderOrderIdleLast)-1]
		if got != "CustomFolder" {
			t.Fatalf("last FolderOrderIdleLast = %s; want CustomFolder", got)
		}
	}
}

func TestConfigArchiveDefined(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"INBOX": "Archive",
			"Junk":  "ArchiveJunk",
		},
	})

	{
		got := len(fc.folderToArchive)
		if got != 2 {
			t.Fatalf("len(FolderToArchive) = %d; want 2", got)
		}
	}
	{
		got := fc.folderToArchive["INBOX"]
		if got != "Archive" {
			t.Fatalf("FolderToArchive[INBOX] = %s; want Archive", got)
		}
	}
	{
		got := fc.folderToArchive["Junk"]
		if got != "ArchiveJunk" {
			t.Fatalf("FolderToArchive[Junk] = %s; want ArchiveJunk", got)
		}
	}
}

func TestConfigArchiveDefinedWithDefaultFolders(t *testing.T) {
	fc := createForwardConfig(&configImap{
		ArchiveFolders: map[string]string{
			"INBOX": "Archive",
			"Junk":  "ArchiveJunk",
		},
	})

	{
		got := len(fc.folderToArchive)
		if got != 2 {
			t.Fatalf("len(FolderToArchive) = %d; want 2", got)
		}
	}
	{
		got := fc.folderToArchive["INBOX"]
		if got != "Archive" {
			t.Fatalf("FolderToArchive[INBOX] = %s; want Archive", got)
		}
	}
	{
		got := fc.folderToArchive["Junk"]
		if got != "ArchiveJunk" {
			t.Fatalf("FolderToArchive[Junk] = %s; want ArchiveJunk", got)
		}
	}
}

func TestConfigArchivePartial(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"INBOX": "Archive",
		},
	})

	{
		got := len(fc.folderToArchive)
		if got != 1 {
			t.Fatalf("len(FolderToArchive) = %d; want 1", got)
		}
	}
	{
		got := fc.folderToArchive["INBOX"]
		if got != "Archive" {
			t.Fatalf("FolderToArchive[INBOX] = %s; want Archive", got)
		}
	}
}

func TestConfigArchivePartialWithFallback(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"Junk": "ArchiveJunk",
			"*":    "Archive",
		},
	})

	{
		got := len(fc.folderToArchive)
		if got != 2 {
			t.Fatalf("len(FolderToArchive) = %d; want 2", got)
		}
	}
	{
		got := fc.folderToArchive["INBOX"]
		if got != "Archive" {
			t.Fatalf("FolderToArchive[INBOX] = %s; want Archive", got)
		}
	}
	{
		got := fc.folderToArchive["Junk"]
		if got != "ArchiveJunk" {
			t.Fatalf("FolderToArchive[Junk] = %s; want ArchiveJunk", got)
		}
	}
}

func TestConfigArchiveOnlyFallback(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		ArchiveFolders: map[string]string{
			"*": "Archive",
		},
	})

	{
		got := len(fc.folderToArchive)
		if got != 2 {
			t.Fatalf("len(FolderToArchive) = %d; want 2", got)
		}
	}
	{
		got := fc.folderToArchive["INBOX"]
		if got != "Archive" {
			t.Fatalf("FolderToArchive[INBOX] = %s; want Archive", got)
		}
	}
	{
		got := fc.folderToArchive["Junk"]
		if got != "Archive" {
			t.Fatalf("FolderToArchive[Junk] = %s; want Archive", got)
		}
	}
}

func TestConfigFailedDefined(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		FailedFolders: map[string]string{
			"INBOX": "Failed",
			"Junk":  "FailedJunk",
		},
	})

	{
		got := len(fc.folderToFailed)
		if got != 2 {
			t.Fatalf("len(FolderToFailed) = %d; want 2", got)
		}
	}
	{
		got := fc.folderToFailed["INBOX"]
		if got != "Failed" {
			t.Fatalf("FolderToFailed[INBOX] = %s; want Failed", got)
		}
	}
	{
		got := fc.folderToFailed["Junk"]
		if got != "FailedJunk" {
			t.Fatalf("FolderToFailed[Junk] = %s; want FailedJunk", got)
		}
	}
}

func TestConfigFailedPartial(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		FailedFolders: map[string]string{
			"INBOX": "Failed",
		},
	})

	{
		got := len(fc.folderToFailed)
		if got != 1 {
			t.Fatalf("len(FolderToFailed) = %d; want 1", got)
		}
	}
	{
		got := fc.folderToFailed["INBOX"]
		if got != "Failed" {
			t.Fatalf("FolderToFailed[INBOX] = %s; want Failed", got)
		}
	}
}

func TestConfigFailedPartialWithFallback(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX": []string{"INBOX"},
			"Junk":  []string{"SPAM"},
		},
		FailedFolders: map[string]string{
			"Junk": "FailedJunk",
			"*":    "Failed",
		},
	})

	{
		got := len(fc.folderToFailed)
		if got != 2 {
			t.Fatalf("len(FolderToFailed) = %d; want 2", got)
		}
	}
	{
		got := fc.folderToFailed["INBOX"]
		if got != "Failed" {
			t.Fatalf("FolderToFailed[INBOX] = %s; want Failed", got)
		}
	}
	{
		got := fc.folderToFailed["Junk"]
		if got != "FailedJunk" {
			t.Fatalf("FolderToFailed[Junk] = %s; want FailedJunk", got)
		}
	}
}

func TestConfigNeverMarkSpam(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX":        []string{"INBOX"},
			"CustomFolder": []string{"INBOX"},
			"Junk":         []string{"SPAM"},
		},
		NeverMarkSpam: map[string]bool{
			"INBOX":        true,
			"CustomFolder": false,
		},
	})

	{
		got := len(fc.folderToNeverMarkSpam)
		if got != 3 {
			t.Fatalf("len(FolderToNeverMarkSpam) = %d; want 3", got)
		}
	}
	{
		got := fc.folderToNeverMarkSpam["INBOX"]
		if !got {
			t.Fatalf("FolderToNeverMarkSpam[INBOX] = %v; want true", got)
		}
	}
	{
		got := fc.folderToNeverMarkSpam["CustomFolder"]
		if got {
			t.Fatalf("FolderToNeverMarkSpam[CustomFolder] = %v; want false", got)
		}
	}
	{
		got := fc.folderToNeverMarkSpam["Junk"]
		if got {
			t.Fatalf("FolderToNeverMarkSpam[Junk] = %v; want false", got)
		}
	}
}

func TestConfigNeverMarkSpamDefault(t *testing.T) {
	fc := createForwardConfig(&configImap{})

	got := fc.folderToNeverMarkSpam["Junk"]
	if !got {
		t.Fatalf("FolderToNeverMarkSpam[Junk] = %v; want true", got)
	}
}

func TestConfigProcessForCalendar(t *testing.T) {
	fc := createForwardConfig(&configImap{
		Folders: map[string]([]string){
			"INBOX":        []string{"INBOX"},
			"CustomFolder": []string{"INBOX"},
			"Junk":         []string{"SPAM"},
		},
		ProcessForCalendar: map[string]bool{
			"CustomFolder": true,
			"Junk":         false,
		},
	})

	{
		got := len(fc.folderToProcessForCalendar)
		if got != 3 {
			t.Fatalf("len(FolderToProcessForCalendar) = %d; want 3", got)
		}
	}
	{
		got := fc.folderToProcessForCalendar["INBOX"]
		if !got {
			t.Fatalf("FolderToProcessForCalendar[INBOX] = %v; want true", got)
		}
	}
	{
		got := fc.folderToProcessForCalendar["CustomFolder"]
		if !got {
			t.Fatalf("FolderToProcessForCalendar[CustomFolder] = %v; want true", got)
		}
	}
	{
		got := fc.folderToProcessForCalendar["Junk"]
		if got {
			t.Fatalf("FolderToProcessForCalendar[Junk] = %v; want false", got)
		}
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
		"INBOX": []uint32{1},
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
		got := len(msg.Labels)
		if got != 1 {
			t.Fatalf("len(msg.labels) = %d; want 1", got)
		}
	}
	{
		got := msg.Labels[0]
		if got != "INBOX" {
			t.Fatalf("msg.labels[0] = %s; want INBOX", got)
		}
	}
}

func TestForwardWithLabels(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": []uint32{1},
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
		got := len(msg.Labels)
		if got != 2 {
			t.Fatalf("len(msg.labels) = %d; want 2", got)
		}
	}
	{
		got := make(map[string](struct{}))
		for _, label := range msg.Labels {
			got[label] = struct{}{}
		}
		for _, want := range []string{"Label1", "Label2"} {
			if _, ok := got[want]; !ok {
				t.Fatalf("msg.labels does not contain %s", want)
			}
		}
	}
}

func TestForwardMultipleFolders(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX":        []uint32{2},
		"CustomFolder": []uint32{1},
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

	{
		got := len(inbox.Messages)
		if got != 2 {
			t.Fatalf("len(inbox.messages) = %d; want 2", got)
		}
	}

	{
		labels := make(map[string](struct{}))
		for _, msg := range inbox.Messages {
			got := len(msg.Labels)
			if got != 1 {
				t.Fatalf("len(msg.messages) = %d; want 1", got)
			}

			labels[msg.Labels[0]] = struct{}{}
		}

		{
			got := len(labels)
			if got != 2 {
				t.Fatalf("len(labels) = %d; want 2", got)
			}

			for _, want := range []string{"INBOX", "CustomLabel"} {
				if _, ok := labels[want]; !ok {
					t.Fatalf("labels does not contain %s", want)
				}
			}
		}
	}
}

func TestForwardSetsNeverMarkSpam(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": []uint32{1},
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
			t.Fatalf("len(inbox.messages) = %d; want 1", got)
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
		"INBOX": []uint32{1},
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
			t.Fatalf("len(inbox.messages) = %d; want 1", got)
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
		"INBOX": []uint32{1},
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

		mailboxes := make(map[string]struct{})
		for _, cmd := range selects {
			mailboxes[cmd.Mailbox] = struct{}{}
		}

		{
			got := len(mailboxes)
			if got != 2 {
				t.Fatalf("len(mailboxes) = %d; want 2", got)
			}
		}

		for _, want := range []string{"Junk", "INBOX"} {
			if _, ok := mailboxes[want]; !ok {
				t.Fatalf("mailboxes does not contain %s", want)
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
		{
			deleteFlag := false
			for _, flag := range store.Flags.Flags {
				if flag == imap.FlagDeleted {
					deleteFlag = true
				}
			}

			if !deleteFlag {
				t.Fatalf("IMAP STORE missing the /Deleted flag")
			}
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
		"INBOX": []uint32{1},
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
}

func TestForwardArchiveUsesImapCopy(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": []uint32{1},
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

func TestForwardRetriesMessage(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": []uint32{1},
	}, false)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": []string{"INBOX"},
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

func TestForwardMovesFailedMessage(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": []uint32{1},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": []string{"INBOX"},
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
		msg := inbox.Messages[1]
		if !strings.Contains(string(msg.Envelope), "Message Import Failure") {
			t.Fatalf("inbox.Messages[1] does not look like a failure notification from turbogmailify")
		}
	}
}

func TestForwardSkipsFailedMessage(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX": []uint32{1},
	}, true)
	defer ts.CloseServer()

	config := &configImap{Address: addr, Folders: map[string]([]string){
		"INBOX": []string{"INBOX"},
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
		msg := inbox.Messages[1]
		if !strings.Contains(string(msg.Envelope), "Message Import Failure") {
			t.Fatalf("inbox.Messages[1] does not look like a failure notification from turbogmailify")
		}
	}
}

func TestFolderSelectOrderMatchesConfig(t *testing.T) {
	ts, addr := mocks.CreateTestServer(map[string]([]uint32){
		"INBOX":        []uint32{1},
		"Junk":         []uint32{2},
		"CustomFolder": []uint32{3},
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
		"INBOX":        []uint32{1},
		"Junk":         []uint32{2},
		"CustomFolder": []uint32{3},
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
