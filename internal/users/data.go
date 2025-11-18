package users

type UserDetails struct {
	Phone string
}

type User struct {
	Id      int
	Name    string
	Age     int
	Address string
	Details UserDetails
}