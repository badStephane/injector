package main

import ("os"
		"fmt"
		"os/exec")

func main() {
	filename1 := "file1.go"
	filename2 := "file2.go"
	
	file1 := `
	package main
	import "fmt"
	func main(){
		fmt.Println("01");
	}`

	file2 := `
	package main
	import "fmt"
	func main(){
		fmt.Println("Hello World!");
	}`

	err := os.WriteFile(filename1, []byte(file1), 0644)
	if err != nil {
		panic(err)
	}
	cmd := exec.Command("go", "build", "-o", "bin1", filename1)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Println("❌ Erreur compilation:", err)
		fmt.Println("Sortie:", string(out))
		return
	}
	fmt.Println("✅ Fichier 1 compilé.")
	os.Remove(filename1)

	err = os.WriteFile(filename2, []byte(file2), 0644)
	if err != nil {
		panic(err)
	}
	cmd = exec.Command("go", "build", "-o", "bin2", filename2)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Println("❌ Erreur compilation:", err)
		fmt.Println("Sortie:", string(out))
		return
	}
	fmt.Println("✅ Fichier 2 compilé.")
	os.Remove(filename1)
	os.Remove(filename2)

}