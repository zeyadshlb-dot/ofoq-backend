package live

import (
	"encoding/json"
	"io"
	"log"
	"time"

	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v3"
)

// ConfigureWebRTCEngine prepares media capabilities.
func ConfigureWebRTCEngine() *webrtc.MediaEngine {
	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		log.Println("MediaEngine err:", err)
	}
	return m
}

var webrtcAPI *webrtc.API

func init() {
	m := ConfigureWebRTCEngine()
	webrtcAPI = webrtc.NewAPI(webrtc.WithMediaEngine(m))
}

// HandleInstructorOffer manages incoming teacher media and forwards it to local tracks.
func (room *Room) HandleInstructorOffer(offer webrtc.SessionDescription, client *Client) (*webrtc.SessionDescription, error) {
	if client.PC != nil {
		client.PC.Close()
	}
	pc, err := webrtcAPI.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, err
	}
	client.PC = pc
	room.Instructor = client

	// Clear old tracks on new instructor offer to avoid stale media
	room.Mutex.Lock()
	room.LocalTracks = make(map[string]*webrtc.TrackLocalStaticRTP)
	room.Mutex.Unlock()

	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		log.Printf("Instructor PC State: %s\n", s.String())
	})

	// Allow receiving tracks
	pc.OnTrack(func(trackRemote *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		log.Printf("Instructor Track Started: %s (Kind: %s)\n", trackRemote.ID(), trackRemote.Kind().String())

		// Create a dynamic local track with the same codec
		localTrack, err := webrtc.NewTrackLocalStaticRTP(trackRemote.Codec().RTPCodecCapability, trackRemote.ID(), trackRemote.StreamID())
		if err != nil {
			log.Println("Local track err:", err)
			return
		}

		room.Mutex.Lock()
		room.LocalTracks[trackRemote.ID()] = localTrack
		
		if trackRemote.Kind() == webrtc.RTPCodecTypeVideo {
			// Send PLI on interval so the publisher pushes a keyframe
			go func() {
				ticker := time.NewTicker(time.Second * 3)
				defer ticker.Stop()
				for range ticker.C {
					if errSend := pc.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: uint32(trackRemote.SSRC())}}); errSend != nil {
						return // Stop when PC is closed
					}
				}
			}()
		}

		// Notify students to restart connection to pick up new tracks
		msg := WsMessage{Event: "teacher_joined"}
		b, _ := json.Marshal(msg)
		for id, c := range room.Clients {
			if !c.IsTeacher {
				select {
				case c.Send <- b:
				default:
					close(c.Send)
					delete(room.Clients, id)
				}
			}
		}
		room.Mutex.Unlock()

		// Read packets from the instructor and write to the local track for broadcasting
		go func() {
			packetCount := 0
			rtpBuf := make([]byte, 1500)
			for {
				i, _, readErr := trackRemote.Read(rtpBuf)
				if readErr != nil {
					log.Printf("Read track error (%s): %v\n", trackRemote.Kind().String(), readErr)
					if readErr == io.EOF {
						return
					}
					return
				}
				packetCount++
				if packetCount%500 == 0 {
					log.Printf("Received %d packets from instructor (%s)\n", packetCount, trackRemote.Kind().String())
				}
				if _, writeErr := localTrack.Write(rtpBuf[:i]); writeErr != nil {
					// Ignore transient write errors
				}
			}
		}()
	})

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		candJSON, _ := json.Marshal(c.ToJSON())
		msg := WsMessage{Event: "candidate", Data: string(candJSON)}
		b, _ := json.Marshal(msg)
		select {
		case client.Send <- b:
		default:
		}
	})

	if err := pc.SetRemoteDescription(offer); err != nil {
		return nil, err
	}

	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		return nil, err
	}

	if err = pc.SetLocalDescription(answer); err != nil {
		return nil, err
	}

	return pc.LocalDescription(), nil
}

// HandleStudentOffer takes the student's offer and answers with the teacher's broadcasted tracks.
func (room *Room) HandleStudentOffer(offer webrtc.SessionDescription, client *Client) (*webrtc.SessionDescription, error) {
	if client.PC != nil {
		client.PC.Close()
	}
	pc, err := webrtcAPI.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, err
	}
	client.PC = pc

	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		log.Printf("Student PC State (%s): %s\n", client.ID, s.String())
	})

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		candJSON, _ := json.Marshal(c.ToJSON())
		msg := WsMessage{Event: "candidate", Data: string(candJSON)}
		b, _ := json.Marshal(msg)
		select {
		case client.Send <- b:
		default:
		}
	})

	if err := pc.SetRemoteDescription(offer); err != nil {
		return nil, err
	}

	room.Mutex.RLock()
	// Add existing broadcast tracks to the student PC after remote description is set
	// so Pion maps the tracks securely to matching remote transceivers by kind.
	for _, localTrack := range room.LocalTracks {
		rtpSender, errAdd := pc.AddTrack(localTrack)
		if errAdd != nil {
			log.Println("AddTrack err:", errAdd)
		} else {
			// Read incoming RTCP packets. Without this, interceptors' buffer gets full and ICE fails.
			go func() {
				rtcpBuf := make([]byte, 1500)
				for {
					if _, _, rtcpErr := rtpSender.Read(rtcpBuf); rtcpErr != nil {
						return
					}
				}
			}()
		}
	}
	room.Mutex.RUnlock()

	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		return nil, err
	}

	if err = pc.SetLocalDescription(answer); err != nil {
		return nil, err
	}

	return pc.LocalDescription(), nil
}
