package main

import (
	"io"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

var (
	audioContext *audio.Context
	soundCastRelease *audio.Player
	soundHitWater *audio.Player
	soundBackground *audio.Player
	soundReeling *audio.Player
	soundCatMeow *audio.Player
	reelingSoundPlaying bool
)

func loadSoundEffect(filename string, player **audio.Player) {
	file, err := os.Open(filename)
	if err != nil {
		log.Printf("Warning: Could not load sound %s: %v", filename, err)
		return
	}
	var stream io.Reader
	if len(filename) > 4 && filename[len(filename)-4:] == ".mp3" {
		mp3Stream, err := mp3.DecodeWithoutResampling(file)
		if err != nil {
			file.Close()
			log.Printf("Warning: Could not decode MP3 %s: %v", filename, err)
			return
		}
		stream = mp3Stream
	} else {
		vorbisStream, err := vorbis.DecodeWithoutResampling(file)
		if err != nil {
			file.Close()
			log.Printf("Warning: Could not decode Vorbis %s: %v", filename, err)
			return
		}
		stream = vorbisStream
	}
	
	p, err := audio.NewPlayer(audioContext, stream)
	if err != nil {
		file.Close()
		log.Printf("Warning: Could not create player for %s: %v", filename, err)
		return
	}
	
	*player = p
}

func loadBackgroundMusic(filename string, player **audio.Player) {
	file, err := os.Open(filename)
	if err != nil {
		log.Printf("Warning: Could not load background music %s: %v", filename, err)
		return
	}
	var stream io.ReadSeeker
	var length int64
	if len(filename) > 4 && filename[len(filename)-4:] == ".mp3" {
		mp3Stream, err := mp3.DecodeWithoutResampling(file)
		if err != nil {
			file.Close()
			log.Printf("Warning: Could not decode MP3 %s: %v", filename, err)
			return
		}
		stream = mp3Stream
		length = mp3Stream.Length()
	} else {
		vorbisStream, err := vorbis.DecodeWithoutResampling(file)
		if err != nil {
			file.Close()
			log.Printf("Warning: Could not decode Vorbis %s: %v", filename, err)
			return
		}
		stream = vorbisStream
		length = vorbisStream.Length()
	}
	
	loop := audio.NewInfiniteLoop(stream, length)
	
	p, err := audio.NewPlayer(audioContext, loop)
	if err != nil {
		file.Close()
		log.Printf("Warning: Could not create player for background music: %v", err)
		return
	}
	
	*player = p
}

