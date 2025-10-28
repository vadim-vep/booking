package main

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/vadim-vep/booking/internal/models"
	mail "github.com/xhit/go-simple-mail/v2"
)

func listenForMail() {
	go func() {
		for {
			msg := <-app.MailChan
			sendMsg(msg)
		}
	}()

}

func sendMsg(m models.MailData) {
	server := mail.NewSMTPClient()
	server.Host = "localhost"
	server.Port = 1025
	server.KeepAlive = false
	server.ConnectTimeout = 10 * time.Second
	server.SendTimeout = 10 * time.Second

	client, err := server.Connect()
	if err != nil {
		errorLog.Println(err)
		return
	}

	email := mail.NewMSG()

	email.SetFrom(m.From).AddTo(m.To).SetSubject(m.Subject)
	if m.Template == "" {
		email.SetBody(mail.TextHTML, string(m.Content))
	} else {
		data, err := os.ReadFile("./email-templates/" + m.Template)
		if err != nil {
			errorLog.Println(err)
			return
		}

		mailTemplate := string(data)
		msgToSend := strings.Replace(mailTemplate, "[%body%]", string(m.Content), 1)
		email.SetBody(mail.TextHTML, msgToSend)

	}

	err = email.Send(client)

	if err != nil {
		errorLog.Println(err)
	} else {
		log.Println("Email sent")
	}
}
