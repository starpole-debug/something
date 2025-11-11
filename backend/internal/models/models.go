package models

import "time"

type Role struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Subtitle    string    `json:"subtitle"`
    Avatar      string    `json:"avatar"`
    Description string    `json:"description"`
    Badges      []string  `json:"badges"`
    Stats       RoleStats `json:"stats"`
    Profile     string    `json:"profile,omitempty"`
    Examples    string    `json:"examples,omitempty"`
    Changelog   []Change  `json:"changelog,omitempty"`
    Reviews     []Review  `json:"reviews,omitempty"`
}

type RoleStats struct {
    Sessions string `json:"sessions"`
    Rating   string `json:"rating"`
    Trending string `json:"trending"`
}

type Change struct {
    ID      string    `json:"id"`
    Version string    `json:"version"`
    Summary string    `json:"summary"`
    Date    time.Time `json:"date"`
}

type Review struct {
    ID      string    `json:"id"`
    Author  string    `json:"author"`
    Rating  float64   `json:"rating"`
    Comment string    `json:"comment"`
    Created time.Time `json:"created"`
}

type ChatMessage struct {
    ID           string       `json:"id"`
    SessionID    string       `json:"sessionId"`
    Author       string       `json:"author"`
    AuthorLabel  string       `json:"authorLabel"`
    HTML         string       `json:"html"`
    Timestamp    time.Time    `json:"timestamp"`
    Citations    []Citation   `json:"citations"`
    Vector       []float32    `json:"-"`
    Mode         string       `json:"mode"`
    Attachments  []Attachment `json:"attachments,omitempty"`
}

type Citation struct {
    ID    string `json:"id"`
    Title string `json:"title"`
    URL   string `json:"url,omitempty"`
}

type Attachment struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Type        string    `json:"type"`
    Source      string    `json:"source"`
    Created     time.Time `json:"created"`
}

type MemoryCapsule struct {
    ID      string    `json:"id"`
    Title   string    `json:"title"`
    Summary string    `json:"summary"`
    Pinned  bool      `json:"pinned"`
    Created time.Time `json:"created"`
}

type ChatSession struct {
    ID          string          `json:"id"`
    RoleID      string          `json:"roleId"`
    RoleName    string          `json:"roleName"`
    Mode        string          `json:"mode"`
    Messages    []ChatMessage   `json:"messages"`
    NextActions []NextAction    `json:"nextActions"`
    Attachments []Attachment    `json:"attachments"`
    Capsules    []MemoryCapsule `json:"capsules"`
    Created     time.Time       `json:"created"`
}

type NextAction struct {
    ID      string `json:"id"`
    Label   string `json:"label"`
    Prefill string `json:"prefill"`
}

type Placement struct {
    ID          string    `json:"id"`
    Slot        string    `json:"slot"`
    RoleID      string    `json:"roleId"`
    Weight      int       `json:"weight"`
    ActivatedAt time.Time `json:"activatedAt"`
}

type KPI struct {
    Key    string `json:"key"`
    Label  string `json:"label"`
    Value  string `json:"value"`
    Target string `json:"target"`
}

type Notification struct {
    ID       string    `json:"id"`
    Title    string    `json:"title"`
    Body     string    `json:"body"`
    Time     time.Time `json:"time"`
    Category string    `json:"category"`
}

type UIConfig struct {
    Placeholders map[string]string `json:"placeholders"`
    Toggles      map[string]bool   `json:"toggles"`
}
