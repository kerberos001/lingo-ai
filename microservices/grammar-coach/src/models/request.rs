use serde::Deserialize;

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct VerificationPayload {
    pub messages: Vec<UserMessage>,
    pub grammar_errors: Vec<GrammarError>,
    pub progress: UserProgress,
}

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct UserMessage {
    pub id: String,
    pub sender: String,
    pub timestamp: String,
    pub r#type: String, // "type" is a reserved keyword in Rust, so we use r#
    pub text: String,
    pub audio_url: String,
}

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct GrammarError {
    pub id: String,
    pub original_text: String,
    pub correction: String,
    pub source: String,
}

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct UserProgress {
    pub tip: String,
    pub feedback: String,
    pub achievement: String,
    pub progress_percentage: u8,
}
