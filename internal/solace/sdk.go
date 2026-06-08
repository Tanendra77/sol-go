package solace

import (
	"time"

	"solace.dev/go/messaging"
	sol "solace.dev/go/messaging/pkg/solace"
	"solace.dev/go/messaging/pkg/solace/config"
	"solace.dev/go/messaging/pkg/solace/message"
	"solace.dev/go/messaging/pkg/solace/resource"
)

const terminateGrace = 5 * time.Second

// Dial connects to a real Solace broker using basic auth. Satisfies the Dialer type.
func Dial(cfg ConnectionConfig) (Session, error) {
	props := config.ServicePropertyMap{
		config.TransportLayerPropertyHost: cfg.Host,
		config.ServicePropertyVPNName:     cfg.VPN,
	}
	if cfg.ClientName != "" {
		props[config.ClientPropertyName] = cfg.ClientName
	}
	svc, err := messaging.NewMessagingServiceBuilder().
		FromConfigurationProvider(props).
		WithAuthenticationStrategy(
			config.BasicUserNamePasswordAuthentication(cfg.Username, cfg.Password),
		).
		Build()
	if err != nil {
		return nil, err
	}
	if err := svc.Connect(); err != nil {
		return nil, err
	}
	return &sdkSession{svc: svc}, nil
}

type sdkSession struct{ svc sol.MessagingService }

func (s *sdkSession) NewPublisher() (Publisher, error) {
	p, err := s.svc.CreateDirectMessagePublisherBuilder().OnBackPressureReject(0).Build()
	if err != nil {
		return nil, err
	}
	if err := p.Start(); err != nil {
		return nil, err
	}
	return &sdkPublisher{svc: s.svc, pub: p}, nil
}

func (s *sdkSession) NewReceiver(topic string) (Receiver, error) {
	r, err := s.svc.CreateDirectMessageReceiverBuilder().
		WithSubscriptions(resource.TopicSubscriptionOf(topic)).
		Build()
	if err != nil {
		return nil, err
	}
	if err := r.Start(); err != nil {
		return nil, err
	}
	ch := make(chan Message, 1024)
	if err := r.ReceiveAsync(func(m message.InboundMessage) {
		b, _ := m.GetPayloadAsBytes()
		dest := m.GetDestinationName()
		select {
		case ch <- Message{Topic: dest, Payload: b}:
		default: // drop under backpressure; never block the SDK callback thread
		}
	}); err != nil {
		_ = r.Terminate(terminateGrace)
		return nil, err
	}
	return &sdkReceiver{recv: r, ch: ch}, nil
}

func (s *sdkSession) Close() error { return s.svc.Disconnect() }

type sdkPublisher struct {
	svc sol.MessagingService
	pub sol.DirectMessagePublisher
}

func (p *sdkPublisher) Publish(topic string, payload []byte) error {
	msg, err := p.svc.MessageBuilder().BuildWithByteArrayPayload(payload)
	if err != nil {
		return err
	}
	return p.pub.Publish(msg, resource.TopicOf(topic))
}

func (p *sdkPublisher) Close() error { return p.pub.Terminate(terminateGrace) }

type sdkReceiver struct {
	recv sol.DirectMessageReceiver
	ch   chan Message
}

func (r *sdkReceiver) Messages() <-chan Message { return r.ch }
func (r *sdkReceiver) Close() error             { return r.recv.Terminate(terminateGrace) }
