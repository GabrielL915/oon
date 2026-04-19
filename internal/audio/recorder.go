package audio

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"

	"github.com/gen2brain/malgo"
)

type MicDevice struct {
	Name string
	ID   malgo.DeviceID
}

type Recorder struct {
	ctx    *malgo.AllocatedContext
	device *malgo.Device

	mu      sync.Mutex
	samples []byte

	rms atomic.Uint32
}

func NewRecorder() (*Recorder, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}
	return &Recorder{ctx: ctx}, nil
}

func (r *Recorder) ListMics() ([]MicDevice, error) {
	infos, err := r.ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, err
	}
	out := make([]MicDevice, 0, len(infos))
	for _, info := range infos {
		out = append(out, MicDevice{
			Name: info.Name(),
			ID:   info.ID,
		})
	}
	return out, nil
}

func (r *Recorder) Start(mic *MicDevice) error {
	r.mu.Lock()
	r.samples = r.samples[:0]
	r.mu.Unlock()

	cfg := malgo.DefaultDeviceConfig(malgo.Capture)
	cfg.Capture.Format = malgo.FormatS16
	cfg.Capture.Channels = Channels
	cfg.SampleRate = SampleRate
	if mic != nil {
		cfg.Capture.DeviceID = mic.ID.Pointer()
	}

	callbacks := malgo.DeviceCallbacks{
		Data: func(_, input []byte, _ uint32) {
			r.mu.Lock()
			r.samples = append(r.samples, input...)
			r.mu.Unlock()
			r.updateRMS(input)
		},
	}

	dev, err := malgo.InitDevice(r.ctx.Context, cfg, callbacks)
	if err != nil {
		return err
	}
	if err := dev.Start(); err != nil {
		dev.Uninit()
		return err
	}
	r.device = dev
	return nil
}

func (r *Recorder) Stop() error {
	if r.device == nil {
		return errors.New("not recording")
	}
	_ = r.device.Stop()
	r.device.Uninit()
	r.device = nil
	return nil
}

func (r *Recorder) SaveWAV(path string) error {
	r.mu.Lock()
	data := make([]byte, len(r.samples))
	copy(data, r.samples)
	r.mu.Unlock()
	return WriteWAV(path, data)
}

func (r *Recorder) SampleCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.samples) / 2
}

func (r *Recorder) DurationSeconds() float64 {
	return float64(r.SampleCount()) / float64(SampleRate)
}

func (r *Recorder) RMS() float64 {
	return float64(math.Float32frombits(r.rms.Load()))
}

func (r *Recorder) updateRMS(input []byte) {
	if len(input) < 2 {
		return
	}
	var sum float64
	n := len(input) / 2
	for i := 0; i < n; i++ {
		s := int16(uint16(input[i*2]) | uint16(input[i*2+1])<<8)
		f := float64(s) / 32768.0
		sum += f * f
	}
	rms := math.Sqrt(sum / float64(n))
	r.rms.Store(math.Float32bits(float32(rms)))
}

func (r *Recorder) Close() error {
	if r.device != nil {
		r.device.Uninit()
	}
	return r.ctx.Uninit()
}
