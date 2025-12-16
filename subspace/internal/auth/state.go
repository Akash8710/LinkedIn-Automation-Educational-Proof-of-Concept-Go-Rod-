package auth

type LoginState int

const (
	StateReady LoginState = iota
	StateCaptcha
	StateTwoFA
	StateBlocked
)
