package github

type PushEventData struct {
	Ref        string `json:"ref"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Repository struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Owner struct {
			Name string `json:"name"`
			ID   int64  `json:"id"`
		} `json:"owner"`
	}
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
}
