package main

type CreateUserReq struct{
  Name string `json:"name"`
}

type User struct {
	ID string `json:"id"` //struct tags; you can omit some variable while returning json by json: "-"
	Name string `json:"name"`
}