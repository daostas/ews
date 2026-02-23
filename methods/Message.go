package methods

func (s Server) SendMessage(subject, body string, recipients []string, importance Importance) error {
	_, err := s.CreateMessageItem(subject, body, recipients, importance)
	return err
}
