package mqtt

import (
	"crypto/tls"
	"net/url"
	"time"

	"maas-go/pkg/logger"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Client represents an MQTT client wrapper.
type Client struct {
	Conn     mqtt.Client
	cfg      Config
	logger   logger.Logger
	mqttOpts *mqtt.ClientOptions
}

// NewClient initializes a new MQTT client with retry mechanism.
func NewClient(cfg Config, logger logger.Logger) (*Client, error) {
	mqttClient := &Client{
		cfg:    cfg,
		logger: logger,
	}

	mqttClient.createClientOptions()

	return mqttClient, nil
}

// connect handles the MQTT client connection.
func (c *Client) Connect() error {
	c.Conn = mqtt.NewClient(c.mqttOpts)
	token := c.Conn.Connect()
	token.Wait()
	return token.Error()
}

func (c *Client) SetOnConnectHandler(handler mqtt.OnConnectHandler) {
	c.mqttOpts.OnConnect = handler
}

// AddRoute allows adding a new route dynamically.
func (c *Client) AddRoute(topic string, handler mqtt.MessageHandler) {
	c.Conn.AddRoute(topic, handler)
}

// Publish sends a message to a topic.
func (c *Client) Publish(topic string, retained bool, payload interface{}) error {
	token := c.Conn.Publish(topic, byte(c.cfg.Qos), retained, payload)
	token.Wait()
	return token.Error()
}

// Subscribe subscribes to a topic and sets a callback function.
func (c *Client) Subscribe(topic string, callback mqtt.MessageHandler) error {
	token := c.Conn.Subscribe(topic, byte(c.cfg.Qos), callback)
	token.Wait()
	return token.Error()
}

// Disconnect safely disconnects the MQTT client.
func (c *Client) Disconnect() {
	c.Conn.Disconnect(250)
}

// createClientOptions constructs MQTT client options.
func (c *Client) createClientOptions() {
	brokerURL := c.cfg.GetBrokerURL()
	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(c.cfg.ClientId)
	opts.SetKeepAlive(c.cfg.KeepAlive)
	opts.SetPingTimeout(10 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(c.cfg.CredentialsRetryTime)
	opts.SetMaxReconnectInterval(c.cfg.CredentialsRetryTime)
	opts.SetConnectTimeout(c.cfg.CredentialsRetryWait)
	opts.SetResumeSubs(false)
	// opts.SetCleanSession(true)
	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		c.logger.Debugf("Received message:%s from topic: %s", msg.Payload(), msg.Topic())
	})
	opts.SetOrderMatters(false)

	if c.cfg.AuthMode == "usernamepassword" {
		opts.SetUsername(c.cfg.Username)
		opts.SetPassword(c.cfg.Password)
	}

	if c.cfg.SkipCertVerify {
		opts.SetTLSConfig(&tls.Config{InsecureSkipVerify: true})
	}

	opts.OnConnectAttempt = func(broker *url.URL, tlsCfg *tls.Config) *tls.Config {
		c.logger.Infof("Attempting to connect to MQTT broker at %s", c.cfg.GetBrokerURL())
		return tlsCfg
	}
	opts.OnReconnecting = func(mqtt.Client, *mqtt.ClientOptions) {
		c.logger.Infof("Reconnecting to MQTT broker at %s", c.cfg.GetBrokerURL())
	}

	// opts.OnConnect = c.OnConnectHandler
	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		c.logger.Errorf("Connection lost to MQTT broker: %v", err)
	}

	c.mqttOpts = opts

}
