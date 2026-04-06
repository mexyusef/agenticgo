package main

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/mexyusef/agenticgo"
)

type streamingModel struct{}

func (streamingModel) Generate(_ context.Context, req agenticgo.ModelRequest) (agenticgo.ModelResponse, error) {
	return agenticgo.ModelResponse{Content: "answer: " + req.Input}, nil
}

func (streamingModel) Stream(_ context.Context, req agenticgo.ModelRequest) (agenticgo.StreamReader, error) {
	chunks := []*agenticgo.StreamChunk{
		{Type: agenticgo.StreamEventTextDelta, Text: "answer: "},
		{Type: agenticgo.StreamEventTextDelta, Text: req.Input},
		{Type: agenticgo.StreamEventFinish, Done: true},
	}
	return &sliceStream{chunks: chunks}, nil
}

type sliceStream struct {
	chunks []*agenticgo.StreamChunk
	index  int
}

func (s *sliceStream) Next() (*agenticgo.StreamChunk, error) {
	if s.index >= len(s.chunks) {
		return nil, io.EOF
	}
	chunk := s.chunks[s.index]
	s.index++
	return chunk, nil
}

func (s *sliceStream) Close() error { return nil }

func main() {
	agent, err := agenticgo.NewAgent(agenticgo.AgentConfig{
		Name:  "streamer",
		Model: "mock:stream",
	}, streamingModel{})
	if err != nil {
		log.Fatal(err)
	}

	stream, err := agent.Stream(context.Background(), "hello", nil)
	if err != nil {
		log.Fatal(err)
	}
	defer stream.Close()

	for {
		chunk, err := stream.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		if chunk.Text != "" {
			fmt.Print(chunk.Text)
		}
	}
	fmt.Println()
}
