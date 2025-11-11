package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	buildMessage "maas-go/internal/otp-builder-agent/model"
	"maas-go/internal/otp/model"
	"maas-go/pkg/logger"
	"maas-go/pkg/mqtt"
	"sync"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type BuildMessage struct {
	Action string      `json:"action"`
	Build  model.Build `json:"build"`
	User   string      `json:"user"`
	Tenant string      `json:"tenant"`
}

type AgentController struct {
	mqttClient *mqtt.Client
	logger     logger.Logger

	buildQueue   []*BuildMessage
	queueMu      sync.Mutex
	running      bool
	otpBuilder   *OtpBuilderController
	agentID      string
	currentBuild *BuildMessage
}

func NewAgentController(mqttClient *mqtt.Client, logger logger.Logger, otpBuilder *OtpBuilderController, agentID string) *AgentController {
	return &AgentController{
		mqttClient: mqttClient,
		logger:     logger,
		buildQueue: []*BuildMessage{},
		otpBuilder: otpBuilder,
		agentID:    agentID,
	}
}

func (c *AgentController) SubscribeBuildTopic() error {
	topic := fmt.Sprintf("/otp-builder/agent/%s", c.agentID)
	c.logger.Infof("Subscribing to MQTT topic: %s", topic)

	handler := c.BuildMessageHandler()
	if err := c.mqttClient.Subscribe(topic, handler); err != nil {
		c.logger.Errorf("Failed to subscribe: %v", err)
		return err
	}

	c.logger.Infof("Subscribed successfully to topic %s", topic)
	return nil
}

// handleMessage uses your desired signature
func (c *AgentController) BuildMessageHandler() paho.MessageHandler {
	return func(_ paho.Client, msg paho.Message) {
		c.logger.Infof("Received message on topic %s: %s", msg.Topic(), msg.Payload())

		var bMsg BuildMessage
		if err := json.Unmarshal(msg.Payload(), &bMsg); err != nil {
			c.logger.Errorf("Failed to parse build message: %v", err)
			return
		}

		switch bMsg.Action {
		case "start":
			c.logger.Infof("Queueing START build for ID=%d", bMsg.Build.ID)
			c.enqueueBuild(&bMsg)
		case "stop":
			c.logger.Infof("STOP build requested for ID=%d", bMsg.Build.ID)
			c.stopBuild(bMsg.Build.ID)
		default:
			c.logger.Warnf("Unknown build action: %s", bMsg.Action)
		}
	}
}

func (c *AgentController) enqueueBuild(build *BuildMessage) {
	c.queueMu.Lock()
	defer c.queueMu.Unlock()

	c.buildQueue = append(c.buildQueue, build)

	if !c.running {
		go c.runNextBuild()
	}
}

func (c *AgentController) runNextBuild() {
	c.queueMu.Lock()
	if len(c.buildQueue) == 0 {
		c.running = false
		c.queueMu.Unlock()
		return
	}

	build := c.buildQueue[0]
	c.buildQueue = c.buildQueue[1:]
	c.currentBuild = build
	c.running = true
	c.queueMu.Unlock()

	c.publishBuildStatus(build, "", "RUNNING")

	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("panic: %v", r)
			c.logger.Errorf("Build ID=%d panicked: %v", build.Build.ID, err)
			c.publishBuildStatus(build, err.Error(), "FAILED")
		}
		c.currentBuild = nil
		go c.runNextBuild()
	}()
	c.logger.Infof("Starting OTP build ID=%d", build.Build.ID)
	logs, err := c.otpBuilder.RunFullBuild(build)
	c.logger.Infof("RunFullBuild returned, err=%v", err)

	if err != nil {
		if errors.Is(err, ErrBuildStopped) {
			c.logger.Infof("Build ID=%d was stopped by user", build.Build.ID)
			c.publishBuildStatus(build, "", "STOPPED")
		} else {
			c.logger.Errorf("Build ID=%d failed: %v", build.Build.ID, err)
			c.publishBuildStatus(build, logs, "FAILED")
		}
	} else {
		c.publishBuildStatus(build, logs, "COMPLETED")
	}

	c.currentBuild = nil

	go c.runNextBuild()
}

func (c *AgentController) stopBuild(buildID int32) {
	c.queueMu.Lock()
	defer c.queueMu.Unlock()

	// If build is running, tell otpBuilder to stop
	if c.running && c.currentBuild != nil && c.currentBuild.Build.ID == buildID {
		c.logger.Infof("Stopping currently running build ID=%d", buildID)
		c.otpBuilder.StopBuild()
		// Do NOT send STOPPED here, RunFullBuild will handle it
		return
	}

	// Otherwise, remove from queue
	for i, build := range c.buildQueue {
		if build.Build.ID == buildID {
			c.buildQueue = append(c.buildQueue[:i], c.buildQueue[i+1:]...)
			c.logger.Infof("Removed build ID=%d from queue", buildID)
			c.publishBuildStatus(build, "", "STOPPED")
			return
		}
	}

	c.logger.Warnf("Build ID=%d not found in queue or running", buildID)
}

func (c *AgentController) publishBuildStatus(build *BuildMessage, logs, status string) {
	topic := fmt.Sprintf("/otp-builder/agent/%s/build/status", c.agentID)

	msg := buildMessage.BuildStatusMessage{
		BuildID: build.Build.ID,
		Status:  status,
		User:    build.User,
		Tenant:  build.Tenant,
		Logs:    logs,
	}

	payload, _ := json.Marshal(msg)
	c.mqttClient.Publish(topic, false, payload)
}
