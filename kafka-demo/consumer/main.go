package main

import (
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

func main() {
	consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": "localhost:9092",
		"group.id":          "my-consumer-group",
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		panic(err)
	}
	defer consumer.Close()

	err = consumer.Subscribe("test", nil)
	if err != nil {
		panic(err)
	}

	fmt.Println("已成功订阅主题 test，开始消费消息...")

	for {
		msg, err := consumer.ReadMessage(-1)
		if err == nil {
			fmt.Printf("接收到消息: %s: %s\n", msg.TopicPartition, string(msg.Value))
		} else {
			fmt.Printf("消费错误: %v\n", err)
		}
	}
}