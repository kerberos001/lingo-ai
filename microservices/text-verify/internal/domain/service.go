package domain

// ProcessTranscription is the domain entry point for text verification.
// LLM / grammar logic can be added here without changing the consumer loop.
func ProcessTranscription(job TranscriptionJob) {
	_ = job
}
