package main

type User struct {
	ID string `json:"id"` //struct tags; you can omit some variable while returning json by json: "-"
	Name string
}