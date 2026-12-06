package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"a-termux/internal/chat"
	"a-termux/internal/device"
	"a-termux/internal/llama"
	"a-termux/internal/model"
)

func printModelList(models []model.Candidate) {
	fmt.Println("Index | Nama Model                         | Ukuran(GB) | RAM Req(GB) | Support Tool")
	fmt.Println("--------------------------------------------------")
	for i, m := range models {
		fmt.Printf("%-2d %-32s | %7.2f | %7.2f | Yes\n",
			i, m.ModelName, float64(m.SizeBytes)/1e9, model.RamRequirementGB(m.SizeBytes))
	}
}

func main() {
	fmt.Println("A-termux AI Agent - chat mode")
	fmt.Println("Ketik 'exit' untuk keluar, 'help' untuk daftar perintah.")
	fmt.Println("--------------------------------------------------")

	// Deteksi perangkat & rekomendasi model
	dev, err := device.Detect()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal deteksi perangkat:", err)
		os.Exit(1)
	}
	fmt.Println("\n--- Deteksi Perangkat ---")
	fmt.Printf("RAM total      : %.2f GB\n", dev.RAMTotalGB)
	fmt.Printf("RAM tersedia   : %.2f GB\n", dev.RAMAvailableGB)
	fmt.Printf("CPU core       : %d\n", dev.CPUCount)
	fmt.Printf("Architecture   : %s\n", dev.Architecture)
	fmt.Printf("Storage free   : %.2f GB\n", dev.StorageFreeGB)

	models, err := model.Curate(dev.RAMAvailableGB)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error saat kurasi model:", err)
	}
	fmt.Printf("\n--- Rekomendasi Model (lolos 3 filter) ---\n")
	if len(models) == 0 {
		fmt.Println("Tidak ditemukan model yang lolos filter.")
	} else {
		printModelList(models)
	}

	// Muat model aktif (kalau ada) ke llama-server.
	var server *llama.Server
	if cfg, err := chat.LoadConfig(); err == nil && cfg.ActiveModel != "" {
		server = loadModel(cfg.ActiveModel)
	}
	defer func() {
		if server != nil {
			_ = server.Close()
		}
	}()

	orch := chat.NewOrchestrator(server)
	fmt.Println("\nChat mode dimulai. Ketik 'exit', 'list', atau 'download <n>'.")

	reader := bufio.NewReader(os.Stdin)
loop:
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break loop
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if strings.HasPrefix(input, "download ") {
			parts := strings.Fields(input)
			if len(parts) != 2 {
				fmt.Println("Usage: download <index>")
				continue
			}
			idx, err := strconv.Atoi(parts[1])
			if err != nil || idx < 0 || idx >= len(models) {
				fmt.Println("Index tidak valid.")
				continue
			}
			m := models[idx]
			fmt.Printf("Downloading %s ...\n", m.ModelName)
			filePath, err := model.DownloadGGUF(m.RepoID, m.FilePath)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Download gagal:", err)
				continue
			}
			if err := chat.SaveConfig(&chat.Config{ActiveModel: filePath}); err != nil {
				fmt.Fprintln(os.Stderr, "Gagal simpan config:", err)
			}
			fmt.Printf("Model %s tersimpan di %s (aktif)\n", m.ModelName, filePath)

			if server != nil {
				_ = server.Close()
				server = nil
			}
			server = loadModel(filePath)
			orch = chat.NewOrchestrator(server)
			continue
		}

		switch input {
		case "exit":
			break loop
		case "help":
			fmt.Println("Perintah:")
			fmt.Println("  exit   - keluar")
			fmt.Println("  help   - tampilkan perintah ini")
			fmt.Println("  list   - tampilkan rekomendasi model")
			fmt.Println("  download <n> - download model ke-<n> dari list")
			continue
		case "list":
			models, err = model.Curate(dev.RAMAvailableGB)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error:", err)
				continue
			}
			if len(models) == 0 {
				fmt.Println("Tidak ditemukan model.")
				continue
			}
			printModelList(models)
			continue
		default:
			out, err := orch.Run(input)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error chat:", err)
				fmt.Println("Maaf, ada masalah memproses permintaan Anda.")
			} else {
				fmt.Println(out)
			}
		}
	}
}

// loadModel menyalakan llama-server untuk path model tertentu.
func loadModel(path string) *llama.Server {
	if _, err := os.Stat(path); err != nil {
		fmt.Fprintf(os.Stderr, "Model tidak ditemukan di %s\n", path)
		return nil
	}
	fmt.Printf("Memuat model: %s ...\n", path)
	srv, err := llama.StartServer(path, 2048)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal memuat model:", err)
		return nil
	}
	fmt.Println("Model siap.")
	return srv
}
