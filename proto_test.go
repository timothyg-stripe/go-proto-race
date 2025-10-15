package prototest

import (
	"sync"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	_ "google.golang.org/protobuf/types/descriptorpb"
)

func TestRace(t *testing.T) {
	var protoIsMapEntryGetters []func() bool
	var protoOptionsGetters []func() protoreflect.ProtoMessage

	descriptors := new(Message).ProtoReflect().Descriptor().Messages()
	for i := range descriptors.Len() {
		typ := descriptors.Get(i)
		protoIsMapEntryGetters = append(protoIsMapEntryGetters, typ.IsMapEntry)
		protoOptionsGetters = append(protoOptionsGetters, typ.Options)
	}

	done1 := make(chan struct{}, 1)
	done2 := make(chan struct{}, 1)
	done1 <- struct{}{}
	done2 <- struct{}{}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range protoIsMapEntryGetters {
			<-done2
			protoIsMapEntryGetters[i]()
			done1 <- struct{}{}
		}
	}()
	go func() {
		defer wg.Done()
		for i := range protoOptionsGetters {
			<-done1
			protoOptionsGetters[i]()
			done2 <- struct{}{}
		}
	}()
	wg.Wait()
}
