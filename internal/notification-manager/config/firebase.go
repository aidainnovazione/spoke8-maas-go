package config

import (
	"context"
	"log"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

var fcmClient *messaging.Client

type FirebaseClient struct {
	ProjectID       string `yaml:"projectId"`
	CredentialsFile string `yaml:"credentialsFile"`
}

func InitFirebase(config *Configuration) (*messaging.Client, error) {
	log.Printf("Loading Firebase credentials from: %s", config.Firebase.CredentialsFile)

	opt := option.WithCredentialsFile(config.Firebase.CredentialsFile)
	app, err := firebase.NewApp(context.Background(), &firebase.Config{ProjectID: config.Firebase.ProjectID}, opt)
	if err != nil {
		log.Fatalf("error initializing app: %v\n", err)
	}

	fcmClient, err = app.Messaging(context.Background())
	if err != nil {
		log.Fatalf("error initializing messaging client: %v\n", err)
	}

	return fcmClient, nil
}
