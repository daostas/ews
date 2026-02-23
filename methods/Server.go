package methods

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"

	"github.com/daostas/ews/config"
	"github.com/daostas/ews/types"
	httpntlm "github.com/vadimi/go-http-ntlm/v2"
)

type Server struct {
	conf config.EWSConfig
}

func NewServer(conf config.EWSConfig) (s Server) {
	if conf.DefaultHeader == nil {
		conf.DefaultHeader = &types.DefaultRequestHeader
	}

	if conf.DefaultEnvelope == nil {
		conf.DefaultEnvelope = &types.DefaultRequestEnvelope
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
		s.conf.Password = string(pass)
	} else {
		pass = []byte(s.conf.Password)
	}

	client := http.Client{}
	switch s.conf.AuthorizationType {
	case config.NTML:
		client.Transport = &httpntlm.NtlmTransport{
			Domain:   "",
			User:     s.conf.Login,
			Password: string(pass),
			RoundTripper: &http.Transport{
				TLSClientConfig: &tls.Config{},
			},
		}
	case config.BasicAuth:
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

	err = xml.Unmarshal(body, &response)
	if err != nil {
		return err
	}

	return nil
}
