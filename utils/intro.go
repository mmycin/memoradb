package utils

import (
    "fmt"
    "strings"
    "time"
    "github.com/gookit/color"
)

// PrintIntro displays the MemoraDB startup banner with animation
func PrintIntro() {
    // ASCII art for MemoraDB
    art := `
███╗   ███╗███████╗███╗   ███╗ ██████╗ ██████╗  █████╗ ██████╗ ██████╗
████╗ ████║██╔════╝████╗ ████║██╔═══██╗██╔══██╗██╔══██╗██╔══██╗██╔══██╗
██╔████╔██║█████╗  ██╔████╔██║██║   ██║██████╔╝███████║██║  ██║██████╔╝
██║╚██╔╝██║██╔══╝  ██║╚██╔╝██║██║   ██║██╔══██╗██╔══██║██║  ██║██╔══██╗
██║ ╚═╝ ██║███████╗██║ ╚═╝ ██║╚██████╔╝██║  ██║██║  ██║██████╔╝██████╔╝
╚═╝     ╚═╝╚══════╝╚═╝     ╚═╝ ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝ ╚═════╝`

    // Tagline and version
    tagline := "⚡ Lightning-fast in-memory key-value database ⚡"
    version := "v1.0.0"
    
    // Clear screen
    fmt.Print("\033[H\033[2J")
    
    // Add top padding
    fmt.Println()
    fmt.Println()
    
    // Define gradient colors
    colors := []color.Style{
        color.New(color.FgCyan, color.OpBold),
        color.New(color.HiCyan, color.OpBold),
    }
    
    lines := strings.Split(art, "\n")
    
    // Animate the ASCII art appearing line by line
    for i, line := range lines {
        if line == "" {
            continue
        }
        
        // Select color based on line index
        colorIndex := i % len(colors)
        selectedColor := colors[colorIndex]
        
        // Add padding for centering
        padding := strings.Repeat(" ", 5)
        selectedColor.Print(padding)
        
        // Character by character animation for first line
        if i == 1 { // First actual line (after empty line)
            for _, char := range line {
                selectedColor.Print(string(char))
                time.Sleep(2 * time.Millisecond)
            }
            fmt.Println()
        } else {
            selectedColor.Println(line)
            time.Sleep(50 * time.Millisecond)
        }
    }
    
    // Add spacing
    fmt.Println()
    
    // Print tagline with gradient effect
    taglinePadding := strings.Repeat(" ", (80-len(tagline))/2)
    fmt.Print(taglinePadding)
    
    // Gradient tagline colors
    taglineColors := []color.Style{
        color.New(color.FgYellow),
        color.New(color.HiYellow),
        color.New(color.FgWhite),
    }
    
    words := strings.Fields(tagline)
    for i, word := range words {
        colorIndex := i % len(taglineColors)
        taglineColors[colorIndex].Print(word + " ")
    }
    fmt.Println()
    
    // Print version
    versionPadding := strings.Repeat(" ", (80-len(version))/2)
    color.New(color.FgGray).Println(versionPadding + version)
    
    // Add spacing before creator info
    fmt.Println()
    
    // Creator info with elegant styling
    creator := "Created by Tahcin Ul Karim (Mycin)"
    creatorPadding := strings.Repeat(" ", (80-len(creator))/2)
    
    // Print with subtle styling
    fmt.Print(creatorPadding)
    color.New(color.LightWhite).Print("Created by ")
    color.New(color.FgMagenta, color.OpBold).Print("Tahcin Ul Karim")
    color.New(color.HiWhite).Print(" (")
    color.New(color.FgCyan, color.OpItalic).Print("Mycin")
    color.New(color.HiWhite).Println(")")
    
    // Add bottom padding
    fmt.Println()
    
    // Add separator line
    separatorColor := color.New(color.FgBlack)
    separator := strings.Repeat("─", 70)
    separatorPadding := strings.Repeat(" ", 5)
    separatorColor.Println(separatorPadding + separator)
    
    // Ready prompt
    fmt.Println()
    readyColor := color.New(color.FgGreen)
    readyColor.Print("     ▶   ")
    color.New(color.FgWhite).Println("MemoraDB is ready. Type '.help' for commands.")
    fmt.Println()
}

// PrintIntroInstant displays the banner without animation for faster startup
func PrintIntroInstant() {
    art := `
███╗   ███╗███████╗███╗   ███╗ ██████╗ ██████╗  █████╗ ██████╗ ██████╗
████╗ ████║██╔════╝████╗ ████║██╔═══██╗██╔══██╗██╔══██╗██╔══██╗██╔══██╗
██╔████╔██║█████╗  ██╔████╔██║██║   ██║██████╔╝███████║██║  ██║██████╔╝
██║╚██╔╝██║██╔══╝  ██║╚██╔╝██║██║   ██║██╔══██╗██╔══██║██║  ██║██╔══██╗
██║ ╚═╝ ██║███████╗██║ ╚═╝ ██║╚██████╔╝██║  ██║██║  ██║██████╔╝██████╔╝
╚═╝     ╚═╝╚══════╝╚═╝     ╚═╝ ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═════╝ ╚═════╝`

    // Create gradient effect
    cyan := color.New(color.FgCyan, color.OpBold)
    blue := color.New(color.FgBlue, color.OpBold)
    magenta := color.New(color.FgMagenta, color.OpBold)
    
    fmt.Println()
    fmt.Println()
    
    lines := strings.Split(art, "\n")
    padding := strings.Repeat(" ", 5)
    
    for i, line := range lines {
        if line == "" {
            continue
        }
        
        fmt.Print(padding)
        
        switch {
        case i <= 2:
            cyan.Println(line)
        case i <= 4:
            blue.Println(line)
        default:
            magenta.Println(line)
        }
    }
    
    fmt.Println()
    
    // Centered tagline
    tagline := "⚡ Lightning-fast in-memory key-value database ⚡"
    taglinePadding := strings.Repeat(" ", (80-len(tagline))/2)
    color.New(color.FgYellow, color.OpBold).Println(taglinePadding + tagline)
    
    // Version
    version := "v1.0.0"
    versionPadding := strings.Repeat(" ", (80-len(version))/2)
    color.New(color.FgGray).Println(versionPadding + version)
    
    // Creator info
    fmt.Println()
    creator := "Created by Tahcin Ul Karim (Mycin)"
    creatorPadding := strings.Repeat(" ", (80-len(creator))/2)
    fmt.Print(creatorPadding)
    color.New(color.FgBlack).Print("Created by ")
    color.New(color.FgMagenta, color.OpBold).Print("Tahcin Ul Karim")
    color.New(color.FgBlack).Print(" (")
    color.New(color.FgCyan, color.OpItalic).Print("Mycin")
    color.New(color.FgBlack).Println(")")
    
    fmt.Println()
}

// PrintIntroMinimal displays a compact version of the banner
func PrintIntroMinimal() {
    // Compact MemoraDB logo
    logo := `
     ╔╦╗╔═╗╔╦╗╔═╗╦═╗╔═╗╔╦╗╔╗ 
     ║║║║╣ ║║║║ ║╠╦╝╠═╣ ║║╠╩╗
     ╩ ╩╚═╝╩ ╩╚═╝╩╚═╩ ╩═╩╝╚═╝`
     
    color.New(color.FgCyan, color.OpBold).Println(logo)
    color.New(color.FgWhite).Println("\n     In-Memory Key-Value Database")
    
    // Creator info for minimal version
    color.New(color.FgBlack).Print("     Created by ")
    color.New(color.FgMagenta).Print("Tahcin Ul Karim")
    color.New(color.FgBlack).Print(" (")
    color.New(color.FgCyan).Print("Mycin")
    color.New(color.FgBlack).Println(")")
    
    color.New(color.FgGray).Println("     Ready for commands...")
    fmt.Println()
}
