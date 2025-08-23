package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/common-nighthawk/go-figure"
	"gitlab.com/open-ivoire/backzilla/services"
)

func main() {
	// Options pour le chemin de configuration et exécution immédiate
	configPath := flag.String("C", "config/config.yaml", "Chemin du fichier de configuration YAML")
	flag.StringVar(configPath, "config", "config/config.yaml", "Chemin du fichier de configuration YAML (long format)")
	runNow := flag.Bool("run-now", false, "Exécuter immédiatement les sauvegardes sans planification")
	flag.Parse()

	// Affichage du logo
	banner := figure.NewFigure("BackZilla", "larry3d", true)
	banner.Print()
	fmt.Println()
	// Affichage du message de bienvenue
	fmt.Println("Une bête de sauvegarde 🦖 ")
	fmt.Println("===================================")
	// Affichage de la version
	fmt.Println("Version : 1.0.0")
	// Affichage de l'auteur
	fmt.Println("Auteur : Cheick Oumar DIABY")
	fmt.Println("Email : diabycheickoumar@gmail.com")
	// Affichage du chemin de configuration utilisé
	fmt.Printf("Chemin de configuration : %s\n", *configPath)
	fmt.Println("===================================")
	// Affichage de l'option d'exécution immédiate
	fmt.Println()

	// Démarrage du service principal
	err := services.StartBackupService(*configPath, *runNow)
	if err != nil {
		log.Fatalf("Erreur lors du démarrage du service : %v", err)
	}
}
