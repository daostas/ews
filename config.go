package ews

type Config struct {
	ServerUrl         string `json:"server_url" yaml:"server_url"`
	Login             string `json:"login" yaml:"login"`
	Password          string `json:"password" yaml:"password"`
	PasswordEncrypted bool   `json:"password_encrypted" yaml:"password_encrypted"`
	//Optional
	// TimeoutSeconds - таймаут одного запроса, по умолчанию 30 секунд
	TimeoutSeconds    int               `json:"timeout_seconds" yaml:"timeout_seconds"`
	DisplayName       string            `json:"display_name" yaml:"display_name"`
	AuthorizationType AuthorizationType `json:"authorization_type" yaml:"authorization_type"`
	EnableTraces      bool              `json:"enable_traces" yaml:"enable_traces"`
	DefaultEnvelope   *RequestEnvelope  `json:"default_envelope,omitempty" yaml:"default_envelope"`
	DefaultHeader     *RequestHeader    `json:"default_header,omitempty" yaml:"default_header"`
}

type AuthorizationType int

const (
	BasicAuth AuthorizationType = iota
	NTML
)
