package domain

// TranscriptionJob representa el payload enviado por el audio-processor
type TranscriptionJob struct {
	JobID string `json:"job_id"`
	Msg   string `json:"msg"`
}
