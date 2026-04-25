package main

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

func main() {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": "localhost:9092",
	})
	if err != nil {
		panic(err)
	}
	defer producer.Close()

	topic := "test"

	for i := 0; i < 10; i++ {
		message := fmt.Sprintf("这是第 %d 条消息", i+1)

		err := producer.Produce(&kafka.Message{
			TopicPartition: kafka.TopicPartition{
				Topic:     &topic,
				Partition: kafka.PartitionAny,
			},
			Value: []byte(message),
		}, nil)

		if err != nil {
			fmt.Printf("生产者错误: %v\n", err)
		}
	}

	producer.Flush(15 * 1000)
	fmt.Println("消息已发送完毕")
}