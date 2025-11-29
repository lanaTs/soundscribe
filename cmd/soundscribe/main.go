package main

import (
	"fmt"
	"os"

	// "github.com/go-audio/audio"
	"github.com/go-audio/wav"
)

func main() {
	fmt.Println("hello, soundscribe!")

	fmt.Println("start")

	// testNotes := map[string]float64{
	// 	"C4": 261.63, // До первой октавы
	// 	"D4": 293.66, // Ре первой октавы
	// 	"E4": 329.63, // Ми первой октавы
	// 	"F4": 349.23, // Фа первой октавы
	// 	"G4": 392.00, // Соль первой октавы
	// 	"A4": 440.00, // Ля первой октавы (эталон)
	// 	"B4": 493.88, // Си первой октавы
	// 	"C5": 523.25, // До второй октавы
	// }

	path := "assets/piano_3_c5.wav"

	samples, decoder_SampleRate, err := LoadWAVFile(path)
	if err != nil {
		fmt.Println("error")
	}

	fmt.Println("samples", len(samples))
	fmt.Println("decoder_SampleRate", decoder_SampleRate)

}

func LoadWAVFile(path string) ([]float64, uint32, error) {
	// Открываем файл
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	// Декодируем WAV
	decoder := wav.NewDecoder(f)
	if !decoder.IsValidFile() {
		return nil, 0, fmt.Errorf("invalid WAV file")
	}

	// Читаем все сэмплы
	buf, err := decoder.FullPCMBuffer()
	if err != nil {
		return nil, 0, err
	}

	// Конвертируем в []float64
	samples := make([]float64, len(buf.Data))
	for i, sample := range buf.Data {
		samples[i] = float64(sample) / float64(1<<15) // Нормализуем к [-1, 1]
	}

	return samples, decoder.SampleRate, nil
}
