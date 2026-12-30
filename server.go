package ews

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	httpntlm "github.com/vadimi/go-http-ntlm/v2"
)

const defaultTimeout = 30 * time.Second

// HTTPError - сервер ответил не 200 и не прислал SOAP Fault (401, 403, 502 и т.п.)
type HTTPError struct {
	Action     string
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return strings.TrimSpace(fmt.Sprintf("ews %s: HTTP %d %s %s", e.Action, e.StatusCode, http.StatusText(e.StatusCode), e.Body))
}

func isSoapFault(body []byte) bool {
	var envelope struct {
		Fault *struct{} `xml:"Body>Fault"`
	}
	return xml.Unmarshal(body, &envelope) == nil && envelope.Fault != nil
}

func shorten(body []byte) string {
	const limit = 500
	text := []rune(strings.TrimSpace(string(body)))
	if len(text) > limit {
		return string(text[:limit]) + "..."
	}
	return string(text)
}

type Server struct {
	conf Config
}

func NewServer(conf Config) (s Server) {
	if conf.DefaultHeader == nil {
		conf.DefaultHeader = &DefaultRequestHeader
	}

	if conf.DefaultEnvelope == nil {
		conf.DefaultEnvelope = &DefaultRequestEnvelope
	}

	s.conf = conf
	return
}

func (s Server) GetConfigLogin() string {
	return s.conf.Login
}

func (s Server) GetConfigDisplayName() string {
	return s.conf.DisplayName
}

func (s Server) Call(soapAction string, request interface{}, response interface{}) error {

	xmlRequest, err := xml.Marshal(request)
	if err != nil {
		return fmt.Errorf("ews %s: marshal request: %w", soapAction, err)
	}
	if s.conf.EnableTraces {
		fmt.Println(string(xmlRequest))
	}

	// Создаем POST-запрос
	req, err := http.NewRequest("POST", s.conf.ServerUrl, bytes.NewBuffer(xmlRequest))
	if err != nil {
		return err
	}

	// Устанавливаем заголовки
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("Accept", "text/xml")
	req.Header.Set("SOAPAction", s.conf.DefaultEnvelope.XmlnsM+"/"+soapAction)

	var pass []byte
	if s.conf.PasswordEncrypted {
		pass, err = base64.StdEncoding.DecodeString(s.conf.Password)
		if err != nil {
			return err
		}
	} else {
		pass = []byte(s.conf.Password)
	}

	timeout := defaultTimeout
	if s.conf.TimeoutSeconds > 0 {
		timeout = time.Duration(s.conf.TimeoutSeconds) * time.Second
	}

	client := http.Client{Timeout: timeout}
	switch s.conf.AuthorizationType {
	case NTML:
		client.Transport = &httpntlm.NtlmTransport{
			Domain:   "",
			User:     s.conf.Login,
			Password: string(pass),
			RoundTripper: &http.Transport{
				TLSClientConfig: &tls.Config{},
			},
		}
	case BasicAuth:
		req.SetBasicAuth(s.conf.Login, string(pass))
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if s.conf.EnableTraces {
		fmt.Println(string(body))
	}

	if resp.StatusCode != http.StatusOK && !isSoapFault(body) {
		return &HTTPError{Action: soapAction, StatusCode: resp.StatusCode, Body: shorten(body)}
	}

	err = xml.Unmarshal(body, &response)
	if err != nil {
		return fmt.Errorf("ews %s: parse response: %w", soapAction, err)
	}

	return nil
}
