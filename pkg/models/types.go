package models

// CandidateSlot represents a single candidate date/time option
type CandidateSlot struct {
	Kind        int    `json:"kind"`
	Address     string `json:"address"`
	EventID     string `json:"eventId"`
	Author      string `json:"author"`
	Start       int64  `json:"start"`
	End         int64  `json:"end"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
	TimeZone    string `json:"timeZone"`
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

// Schedule represents a Nostr-based schedule poll
type Schedule struct {
	Kind          int             `json:"kind"`
	Protocol      string          `json:"protocol"`
	Encrypted     bool            `json:"encrypted"`
	PollID        string          `json:"pollId"`
	EventID       string          `json:"eventId"`
	Nevent        string          `json:"nevent"`
	Naddr         string          `json:"naddr"`
	HostPubKey    string          `json:"hostPubkey"`
	HostNpub      string          `json:"hostNpub"`
	HostName      string          `json:"hostName"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Location      string          `json:"location"`
	Deadline      int64           `json:"deadline"`
	Slots         []CandidateSlot `json:"slots"`
	TargetPubKeys []string        `json:"targetPubkeys"`
	CreatedAt     int64           `json:"createdAt"`
	Relays        []string        `json:"relays"`
}

// ParticipantVote represents a user's answer (〇, ×, △) to the candidate slots
type ParticipantVote struct {
	AnswerVersions  map[string]AnswerVersion `json:"answerVersions"`
	PublishedRelays []string                 `json:"publishedRelays"`
	HostPubKey      string                   `json:"hostPubkey"`
	EventID         string                   `json:"eventId"`
	PollID          string                   `json:"pollId"`
	PubKey          string                   `json:"pubkey"`
	Npub            string                   `json:"npub"`
	ParticipantName string                   `json:"participantName"`
	Answers         map[string]string        `json:"answers"` // slotId -> "yes" | "maybe" | "no"
	Comment         string                   `json:"comment"`
	CreatedAt       int64                    `json:"createdAt"`
	UpdatedAt       int64                    `json:"updatedAt"`
}

type AnswerVersion struct {
	ReferenceEventID string `json:"referenceEventId"`
	EventID          string `json:"eventId"`
	CreatedAt        int64  `json:"createdAt"`
	Comment          string `json:"comment"`
}

// SlotSummary aggregates stats for a single candidate slot
type SlotSummary struct {
	SlotID     string   `json:"slotId"`
	YesCount   int      `json:"yesCount"`   // 〇 count
	MaybeCount int      `json:"maybeCount"` // △ count
	NoCount    int      `json:"noCount"`    // × count
	Score      int      `json:"score"`      // (Yes*2 + Maybe*1)
	VoterNames []string `json:"voterNames"`
}

// ScheduleWithVotes encapsulates the schedule along with all received responses and aggregated summaries
type ScheduleWithVotes struct {
	SyncWarning string            `json:"syncWarning"`
	Schedule    Schedule          `json:"schedule"`
	Votes       []ParticipantVote `json:"votes"`
	Summaries   []SlotSummary     `json:"summaries"`
	BestSlots   []string          `json:"bestSlots"` // SlotIDs with top scores
}

// ScheduleSummary represents a brief summary of a schedule for list views
type ScheduleSummary struct {
	Naddr        string `json:"naddr"`
	PollID       string `json:"pollId"`
	EventID      string `json:"eventId"`
	Title        string `json:"title"`
	HostName     string `json:"hostName"`
	HostNpub     string `json:"hostNpub"`
	IsHost       bool   `json:"isHost"`
	SlotCount    int    `json:"slotCount"`
	VoteCount    int    `json:"voteCount"`
	CreatedAt    int64  `json:"createdAt"`
	MyAnswerVote string `json:"myAnswerVote,omitempty"`
}

// AccountInfo holds the current user's Nostr identity and profile
type AccountInfo struct {
	PubKey  string `json:"pubkey"`
	Npub    string `json:"npub"`
	SecKey  string `json:"seckey"`
	Nsec    string `json:"nsec"`
	Name    string `json:"name"`
	About   string `json:"about"`
	Picture string `json:"picture"`
}

// RelayInfo holds relay configuration and status
type RelayInfo struct {
	URL       string `json:"url"`
	Enabled   bool   `json:"enabled"`
	Status    string `json:"status"` // "connected", "disconnected", "error", "checking"
	LatencyMs int64  `json:"latencyMs"`
}

// CreateScheduleRequest is payload from UI to create a schedule
type CreateScheduleRequest struct {
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Location      string          `json:"location"`
	Slots         []CandidateSlot `json:"slots"`
	TargetPubKeys []string        `json:"targetPubkeys"`
	Relays        []string        `json:"relays"`
}

// SubmitVoteRequest is payload from UI to submit or update a vote
type SubmitVoteRequest struct {
	PollID          string            `json:"pollId"`
	HostPubKey      string            `json:"hostPubkey"`
	PollEventID     string            `json:"pollEventId"`
	ParticipantName string            `json:"participantName"`
	Answers         map[string]string `json:"answers"` // slotId -> "yes" | "maybe" | "no"
	Comment         string            `json:"comment"`
	Relays          []string          `json:"relays"`
}

// ParsedNostrID represents decoded information from npub, nsec, note, nevent, naddr, or hex string
type ParsedNostrID struct {
	Type       string   `json:"type"` // "npub", "nsec", "note", "nevent", "naddr", "hex", "poll_id"
	Hex        string   `json:"hex"`
	Kind       int      `json:"kind,omitempty"`
	Pubkey     string   `json:"pubkey,omitempty"`
	Relays     []string `json:"relays,omitempty"`
	Identifier string   `json:"identifier,omitempty"`
}
