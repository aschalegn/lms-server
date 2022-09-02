package models

type Student struct {
	Id         int64    `json:"id"`
	First_name string   `json:"first_name"`
	Last_name  string   `json:"last_name"`
	Email      string   `json:"email"`
	Password   string   `json:"password"`
	Phone      string   `json:"phone"`
	Address    *Address `json:"address"`
	Image      *string  `json:"image"`
	Birthday   string   `json:"birthday"`
	Courses    []Course `json:"courses"`
	Created_at string   `json:"created_at"`
	Updated_at string   `json:"updated_at"`
}
