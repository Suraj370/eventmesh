// Package kafkafanin lets a single consumer subscribe across several Kafka
// topics at once — one reader goroutine per topic, merged onto one channel
// — since kafka-go has no built-in multi-topic subscription. Used by any
// consumer in the mesh that needs a mesh-wide view (analytics, audit)
// rather than one fixed topic.
package kafkafanin

import (
	"context"
	"log"
	"sync"

	"github.com/segmentio/kafka-go"
)

type Message struct {
	Topic string
	Key   []byte
	Value []byte
}

// Fanin starts one reader per topic under the shared consumer group and
// merges their messages onto the returned channel. The channel closes once
// ctx is cancelled and every reader has drained.
func Fanin(ctx context.Context, brokers []string, groupID string, topics []string) <-chan Message {
	out := make(chan Message)
	var wg sync.WaitGroup

	for _, topic := range topics {
		wg.Add(1)
		go func(topic string) {
			defer wg.Done()
			r := kafka.NewReader(kafka.ReaderConfig{
				Brokers: brokers,
				Topic:   topic,
				GroupID: groupID,
			})
			defer r.Close()

			for {
				m, err := r.ReadMessage(ctx)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					log.Printf("[%s] failed to read message: %v", topic, err)
					continue
				}

				select {
				case out <- Message{Topic: topic, Key: m.Key, Value: m.Value}:
				case <-ctx.Done():
					return
				}
			}
		}(topic)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
