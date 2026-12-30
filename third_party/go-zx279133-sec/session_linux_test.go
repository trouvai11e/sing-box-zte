// SPDX-License-Identifier: MIT
package zx279133sec

import (
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSessionCloseWithUsers(t *testing.T) {
	var refs sessionRefs
	var freed atomic.Int32
	free := func() error { freed.Add(1); return nil }
	if !refs.acquire() {
		t.Fatal("initial acquire")
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if refs.acquire() {
				defer refs.release(free)
			}
			_ = refs.close(free)
		}()
	}
	wg.Wait()
	if refs.acquire() || freed.Load() != 0 {
		t.Fatal("closing session reopened or freed while in use")
	}
	refs.release(free)
	_ = refs.close(free)
	if freed.Load() != 1 {
		t.Fatal("expected exactly one release")
	}
}

// Block in the short-message fallback to exercise a real Seal call without
// requiring a SEC device or submitting a synthetic ioctl.
type blockingAEAD struct {
	cipher.AEAD
	entered, resume chan struct{}
}

func (a blockingAEAD) Seal(dst, nonce, plaintext, additionalData []byte) []byte {
	close(a.entered)
	<-a.resume
	return dst
}

func TestGCMCloseDefersKeyCleanup(t *testing.T) {
	sw := blockingAEAD{entered: make(chan struct{}), resume: make(chan struct{})}
	g := &hwGCM{sw: sw, rawKey: []byte{1}, minHWBytes: 1}
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.Seal(nil, make([]byte, gcmStandardNonceSz), nil, nil)
	}()
	<-sw.entered
	if err := g.Close(); err != nil || g.rawKey[0] != 1 {
		t.Error("early key cleanup", err)
	}
	close(sw.resume)
	<-done
	if g.rawKey[0] != 0 {
		t.Fatal("key retained after last release")
	}
}

func TestHMACClosedFallback(t *testing.T) {
	key := []byte("key")
	h := &hwHMACSHA256{sw: hmac.New(sha256.New, key)}
	_ = h.Close()
	for _, size := range []int{32, hmacMaxHWPayload + 1, 8} {
		h.Reset()
		data := make([]byte, size)
		h.Write(data)
		want := hmac.New(sha256.New, key)
		want.Write(data)
		if !hmac.Equal(h.Sum(nil), want.Sum(nil)) {
			t.Fatal("wrong fallback MAC", size)
		}
	}
}
