package auth

func SetNewUsername(s *Service, f func() string) {
	s.newUsername = f
}

var ErrNoSession = errNoSession
