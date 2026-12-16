package domain

type UserRegisteredEvent struct {
	Event string `json:"event"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUserRegisteredEvent(name, email string) UserRegisteredEvent {
	return UserRegisteredEvent{Event: "USER_REGISTERED", Name: name, Email: email}
}
