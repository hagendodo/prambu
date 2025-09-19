package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/AlecAivazis/survey/v2"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Servers []Server `yaml:"servers"`
}

type Server struct {
	Name string `yaml:"name"`
	Host string `yaml:"host"`
	Key  string `yaml:"key"`
}

func main() {
	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".prambu")
	configPath := filepath.Join(configDir, "config.yaml")

	os.MkdirAll(configDir, os.ModePerm)

	var cfg Config
	if _, err := os.Stat(configPath); err == nil {
		data, _ := ioutil.ReadFile(configPath)
		yaml.Unmarshal(data, &cfg)
	}

mainMenu:
	for {
		var mainChoice string
		mainPrompt := &survey.Select{
			Message: "Select action:",
			Options: []string{"Connect server", "Register server", "Edit server", "Delete server", "Exit"},
		}
		survey.AskOne(mainPrompt, &mainChoice)

		switch mainChoice {
		case "Register server":
			registerServer(configPath, &cfg)
		case "Connect server":
			connectServer(&cfg)
		case "Edit server":
			editServer(configPath, &cfg)
		case "Delete server":
			deleteServer(configPath, &cfg)
		case "Exit":
			break mainMenu
		}
	}
}

func saveConfig(configPath string, cfg *Config) {
	data, _ := yaml.Marshal(cfg)
	ioutil.WriteFile(configPath, data, 0644)
}

func registerServer(configPath string, cfg *Config) {
	var name, host, key string
	survey.AskOne(&survey.Input{Message: "Server name:"}, &name)
	survey.AskOne(&survey.Input{Message: "Host (user@host):"}, &host)
	survey.AskOne(&survey.Input{Message: "SSH key path (leave empty for password):"}, &key)

	newServer := Server{Name: name, Host: host, Key: key}
	cfg.Servers = append(cfg.Servers, newServer)
	saveConfig(configPath, cfg)
	fmt.Println("Server registered successfully!")
}

func connectServer(cfg *Config) {
	if len(cfg.Servers) == 0 {
		fmt.Println("No servers registered. Please register first.")
		return
	}

	options := []string{}
	for _, s := range cfg.Servers {
		options = append(options, s.Name)
	}

	var choice string
	survey.AskOne(&survey.Select{
		Message: "Select SSH server:",
		Options: options,
	}, &choice)

	var selected Server
	for _, s := range cfg.Servers {
		if s.Name == choice {
			selected = s
			break
		}
	}

	var cmd *exec.Cmd
	if selected.Key != "" {
		cmd = exec.Command("ssh", "-i", selected.Key, selected.Host)
	} else {
		cmd = exec.Command("ssh", selected.Host)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("Failed to connect:", err)
	}
}

func editServer(configPath string, cfg *Config) {
	if len(cfg.Servers) == 0 {
		fmt.Println("No servers registered.")
		return
	}

	options := []string{}
	for _, s := range cfg.Servers {
		options = append(options, s.Name)
	}

	var choice string
	survey.AskOne(&survey.Select{
		Message: "Select server to edit:",
		Options: options,
	}, &choice)

	var selectedIndex int
	for i, s := range cfg.Servers {
		if s.Name == choice {
			selectedIndex = i
			break
		}
	}

	s := cfg.Servers[selectedIndex]
	var name, host, key string
	survey.AskOne(&survey.Input{Message: "Server name:", Default: s.Name}, &name)
	survey.AskOne(&survey.Input{Message: "Host (user@host):", Default: s.Host}, &host)
	survey.AskOne(&survey.Input{Message: "SSH key path (leave empty for password):", Default: s.Key}, &key)

	cfg.Servers[selectedIndex] = Server{Name: name, Host: host, Key: key}
	saveConfig(configPath, cfg)
	fmt.Println("Server updated successfully!")
}

func deleteServer(configPath string, cfg *Config) {
	if len(cfg.Servers) == 0 {
		fmt.Println("No servers registered.")
		return
	}

	options := []string{}
	for _, s := range cfg.Servers {
		options = append(options, s.Name)
	}

	var choice string
	survey.AskOne(&survey.Select{
		Message: "Select server to delete:",
		Options: options,
	}, &choice)

	var index int
	for i, s := range cfg.Servers {
		if s.Name == choice {
			index = i
			break
		}
	}

	confirm := false
	survey.AskOne(&survey.Confirm{Message: "Are you sure?"}, &confirm)
	if confirm {
		cfg.Servers = append(cfg.Servers[:index], cfg.Servers[index+1:]...)
		saveConfig(configPath, cfg)
		fmt.Println("Server deleted successfully!")
	} else {
		fmt.Println("Deletion canceled.")
	}
}
