package models

type EncryptRequest struct {
	PlainText string `json:"plainText" form:"plainText"`
	Key       string `json:"key" form:"key"`
}
