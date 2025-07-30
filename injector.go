package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run injector.go <binary1> <binary2>")
		os.Exit(1)
	}

	binary1 := os.Args[1]
	binary2 := os.Args[2]

	// Vérifier si les fichiers existent
	for _, file := range []string{binary1, binary2} {
		if _, err := os.Stat(file); err != nil {
			fmt.Printf("❌ Erreur : %s introuvable\n", file)
			os.Exit(1)
		}
	}

	// Créer et compiler le wrapper
	if err := createInjector(binary1, binary2); err != nil {
		fmt.Println("Erreur:", err)
		os.Exit(1)
	}
}

// Crée un injecteur compilé avec go:embed
func createInjector(binary1, binary2 string) error {
	// Nom final du fichier compilé
	outputName := filepath.Base(binary1)

	// Génération du code Go avec go:embed
	code := fmt.Sprintf(`package main

import (
	_ "embed"
	"log"
	"github.com/amenzhinsky/go-memexec"
)

//go:embed %s
var bin1 []byte

//go:embed %s
var bin2 []byte

func main() {
	bins := [][]byte{bin1, bin2}
	for _, bin := range bins {
		exe, err := memexec.New(bin)
		if err != nil {
			log.Fatalf("Erreur memexec: %%v", err)
		}
		defer exe.Close()

		cmd := exe.Command()
		cmd.Stdout = log.Writer()
		cmd.Stderr = log.Writer()

		if err := cmd.Run(); err != nil {
			log.Fatalf("Erreur exécution: %%v", err)
		}
	}
}
`, filepath.Base(binary1), filepath.Base(binary2))

	// Écrire le code wrapper
	err := os.WriteFile("wrapper.go", []byte(code), 0644)
	if err != nil {
		return fmt.Errorf("écriture wrapper.go échouée: %w", err)
	}

	// Compilation du wrapper
	cmd := exec.Command("go", "build", "-o", outputName, "wrapper.go")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("erreur compilation injecteur: %w", err)
	}

	fmt.Printf("✅ Injecteur compilé: %s\n", outputName)

	// Nettoyage
	os.Remove("wrapper.go")
	return nil
}
