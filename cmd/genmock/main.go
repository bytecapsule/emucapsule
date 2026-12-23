// Command genmock generates a large self-declared mock game library for
// testing EmuCapsule end to end.
//
// ROM files are placeholder data. Titles / basic info are real, and covers +
// screenshots + title screens are downloaded from the public
// libretro-thumbnails repository (the same source RetroArch uses), matched
// via partial git clones of each platform repository. Games without a
// thumbnail hit fall back to generated placeholder art.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	_ "image/jpeg" // thumbnail sources may be jpeg
)

// ---- Real game data (hand-verified developer / year / genre; ROMs stay fake) ----

type realGame struct {
	Title   string
	Dev     string
	Year    int
	Genre   string
	Players string
	Multi   []string // multi-disc disc labels
	Alts    []string // extra candidate stems (region variants / aliases)
}

type platformSpec struct {
	dir, collection, shortname, repo, ext string
	controls                              []string
	games                                 []realGame
}

var platforms = []platformSpec{
	{
		dir: "nes", collection: "Nintendo Entertainment System", shortname: "nes",
		repo: "Nintendo_-_Nintendo_Entertainment_System", ext: "nes",
		controls: []string{"D-pad=move", "A=jump / confirm", "B=attack / cancel"},
		games: []realGame{
			{Title: "Super Mario Bros.", Dev: "Nintendo", Year: 1985, Genre: "Platform", Players: "1-2"},
			{Title: "Super Mario Bros. 2", Dev: "Nintendo", Year: 1988, Genre: "Platform", Players: "1-2"},
			{Title: "Super Mario Bros. 3", Dev: "Nintendo", Year: 1988, Genre: "Platform", Players: "1-2"},
			{Title: "The Legend of Zelda", Dev: "Nintendo", Year: 1986, Genre: "Action-adventure", Players: "1"},
			{Title: "Zelda II - The Adventure of Link", Dev: "Nintendo", Year: 1987, Genre: "Action RPG", Players: "1"},
			{Title: "Metroid", Dev: "Nintendo", Year: 1986, Genre: "Action-adventure", Players: "1"},
			{Title: "Kid Icarus", Dev: "Nintendo", Year: 1986, Genre: "Platform", Players: "1"},
			{Title: "Kirby's Adventure", Dev: "HAL Laboratory", Year: 1993, Genre: "Platform", Players: "1"},
			{Title: "Donkey Kong", Dev: "Nintendo", Year: 1986, Genre: "Platform", Players: "1-2"},
			{Title: "Donkey Kong Jr.", Dev: "Nintendo", Year: 1986, Genre: "Platform", Players: "1-2"},
			{Title: "Balloon Fight", Dev: "Nintendo", Year: 1985, Genre: "Action", Players: "1-2"},
			{Title: "Ice Climber", Dev: "Nintendo", Year: 1985, Genre: "Platform", Players: "1-2"},
			{Title: "Excitebike", Dev: "Nintendo", Year: 1985, Genre: "Racing", Players: "1"},
			{Title: "StarTropics", Dev: "Nintendo", Year: 1990, Genre: "Action-adventure", Players: "1"},
			{Title: "Punch-Out!!", Dev: "Nintendo", Year: 1987, Genre: "Sports", Players: "1",
				Alts: []string{"Mike Tyson's Punch-Out!!"}},
			{Title: "Castlevania", Dev: "Konami", Year: 1986, Genre: "Action", Players: "1"},
			{Title: "Castlevania II - Simon's Quest", Dev: "Konami", Year: 1988, Genre: "Action RPG", Players: "1"},
			{Title: "Castlevania III - Dracula's Curse", Dev: "Konami", Year: 1989, Genre: "Action", Players: "1"},
			{Title: "Contra", Dev: "Konami", Year: 1988, Genre: "Shooter", Players: "1-2"},
			{Title: "Gradius", Dev: "Konami", Year: 1986, Genre: "Shooter", Players: "1"},
			{Title: "Life Force", Dev: "Konami", Year: 1988, Genre: "Shooter", Players: "1-2"},
			{Title: "Metal Gear", Dev: "Konami", Year: 1987, Genre: "Stealth", Players: "1"},
			{Title: "Mega Man 2", Dev: "Capcom", Year: 1988, Genre: "Action", Players: "1"},
			{Title: "Mega Man 3", Dev: "Capcom", Year: 1990, Genre: "Action", Players: "1"},
			{Title: "DuckTales", Dev: "Capcom", Year: 1989, Genre: "Platform", Players: "1"},
			{Title: "Double Dragon", Dev: "Technos Japan", Year: 1988, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Double Dragon II - The Revenge", Dev: "Technos Japan", Year: 1989, Genre: "Beat'em up", Players: "1-2"},
			{Title: "River City Ransom", Dev: "Technos Japan", Year: 1989, Genre: "Action RPG", Players: "1-2"},
			{Title: "Battle City", Dev: "Namco", Year: 1985, Genre: "Shooter", Players: "1-2"},
			{Title: "Pac-Man", Dev: "Namco", Year: 1987, Genre: "Puzzle", Players: "1-2"},
			{Title: "Galaga", Dev: "Namco", Year: 1985, Genre: "Shooter", Players: "1-2"},
			{Title: "Dragon Warrior", Dev: "Chunsoft", Year: 1989, Genre: "RPG", Players: "1",
				Alts: []string{"Dragon Quest"}},
			{Title: "Final Fantasy", Dev: "Square", Year: 1990, Genre: "RPG", Players: "1"},
			{Title: "Tetris", Dev: "Nintendo", Year: 1989, Genre: "Puzzle", Players: "1-2"},
			{Title: "Blaster Master", Dev: "Sunsoft", Year: 1988, Genre: "Action-adventure", Players: "1"},
			{Title: "Crystalis", Dev: "SNK", Year: 1990, Genre: "Action RPG", Players: "1"},
		},
	},
	{
		dir: "snes", collection: "Super Nintendo", shortname: "snes",
		repo: "Nintendo_-_Super_Nintendo_Entertainment_System", ext: "smc",
		controls: []string{"D-pad=move", "A=confirm", "B=cancel / attack", "X=special", "Y=switch weapon", "L/R=camera"},
		games: []realGame{
			{Title: "Super Mario World", Dev: "Nintendo EAD", Year: 1990, Genre: "Platform", Players: "1-2"},
			{Title: "Super Mario World 2 - Yoshi's Island", Dev: "Nintendo EAD", Year: 1995, Genre: "Platform", Players: "1"},
			{Title: "The Legend of Zelda - A Link to the Past", Dev: "Nintendo EAD", Year: 1991, Genre: "Action-adventure", Players: "1"},
			{Title: "Super Metroid", Dev: "Nintendo R&D1", Year: 1994, Genre: "Action-adventure", Players: "1"},
			{Title: "Super Mario Kart", Dev: "Nintendo EAD", Year: 1992, Genre: "Racing", Players: "1-2"},
			{Title: "Super Mario RPG - Legend of the Seven Stars", Dev: "Square", Year: 1996, Genre: "RPG", Players: "1"},
			{Title: "EarthBound", Dev: "Ape / HAL", Year: 1994, Genre: "RPG", Players: "1"},
			{Title: "Chrono Trigger", Dev: "Square", Year: 1995, Genre: "RPG", Players: "1"},
			{Title: "Final Fantasy III", Dev: "Square", Year: 1994, Genre: "RPG", Players: "1"},
			{Title: "Secret of Mana", Dev: "Square", Year: 1993, Genre: "Action RPG", Players: "1-2"},
			{Title: "Donkey Kong Country", Dev: "Rare", Year: 1994, Genre: "Platform", Players: "1-2"},
			{Title: "Donkey Kong Country 2 - Diddy's Kong Quest", Dev: "Rare", Year: 1995, Genre: "Platform", Players: "1-2"},
			{Title: "Super Castlevania IV", Dev: "Konami", Year: 1991, Genre: "Action", Players: "1"},
			{Title: "Contra III - The Alien Wars", Dev: "Konami", Year: 1992, Genre: "Shooter", Players: "1-2"},
			{Title: "Mega Man X", Dev: "Capcom", Year: 1993, Genre: "Action", Players: "1"},
			{Title: "Mega Man X2", Dev: "Capcom", Year: 1995, Genre: "Action", Players: "1"},
			{Title: "Kirby Super Star", Dev: "HAL Laboratory", Year: 1996, Genre: "Platform", Players: "1-2"},
			{Title: "Star Fox", Dev: "Nintendo EAD", Year: 1993, Genre: "Shooter", Players: "1"},
			{Title: "F-Zero", Dev: "Nintendo EAD", Year: 1990, Genre: "Racing", Players: "1"},
			{Title: "Super Punch-Out!!", Dev: "Nintendo", Year: 1994, Genre: "Sports", Players: "1"},
			{Title: "Pilotwings", Dev: "Nintendo", Year: 1990, Genre: "Simulation", Players: "1"},
			{Title: "Super Tennis", Dev: "Nintendo", Year: 1990, Genre: "Sports", Players: "1-2"},
			{Title: "Killer Instinct", Dev: "Rare", Year: 1995, Genre: "Fighting", Players: "1-2"},
			{Title: "Mortal Kombat II", Dev: "Acclaim", Year: 1994, Genre: "Fighting", Players: "1-2"},
			{Title: "Tetris Attack", Dev: "Intelligent Systems", Year: 1995, Genre: "Puzzle", Players: "1-2"},
			{Title: "Harvest Moon", Dev: "Natsume", Year: 1996, Genre: "Simulation", Players: "1"},
			{Title: "Final Fight", Dev: "Capcom", Year: 1991, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Street Fighter II Turbo", Dev: "Capcom", Year: 1993, Genre: "Fighting", Players: "1-2"},
			{Title: "Super Ghouls'n Ghosts", Dev: "Capcom", Year: 1991, Genre: "Action", Players: "1"},
			{Title: "Teenage Mutant Ninja Turtles IV - Turtles in Time", Dev: "Konami", Year: 1992, Genre: "Beat'em up", Players: "1-2"},
		},
	},
	{
		dir: "megadrive", collection: "Sega Mega Drive", shortname: "megadrive",
		repo: "Sega_-_Mega_Drive_-_Genesis", ext: "gen",
		controls: []string{"D-pad=move", "A=attack", "B=jump", "C=special"},
		games: []realGame{
			{Title: "Sonic the Hedgehog", Dev: "Sonic Team", Year: 1991, Genre: "Platform", Players: "1"},
			{Title: "Sonic the Hedgehog 2", Dev: "Sonic Team", Year: 1992, Genre: "Platform", Players: "1-2"},
			{Title: "Sonic the Hedgehog 3", Dev: "Sonic Team", Year: 1994, Genre: "Platform", Players: "1-2"},
			{Title: "Sonic & Knuckles", Dev: "Sonic Team", Year: 1994, Genre: "Platform", Players: "1"},
			{Title: "Streets of Rage", Dev: "Sega", Year: 1991, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Streets of Rage 2", Dev: "Sega", Year: 1992, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Golden Axe", Dev: "Sega", Year: 1990, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Gunstar Heroes", Dev: "Treasure", Year: 1993, Genre: "Shooter", Players: "1-2"},
			{Title: "Comix Zone", Dev: "Sega Technical Institute", Year: 1995, Genre: "Action", Players: "1"},
			{Title: "Shinobi III - Return of the Ninja Master", Dev: "Sega", Year: 1993, Genre: "Action", Players: "1"},
			{Title: "Phantasy Star IV", Dev: "Sega", Year: 1994, Genre: "RPG", Players: "1"},
			{Title: "Shining Force II", Dev: "Camelot", Year: 1993, Genre: "RPG", Players: "1"},
			{Title: "Landstalker", Dev: "Climax", Year: 1992, Genre: "Action RPG", Players: "1"},
			{Title: "Beyond Oasis", Dev: "Ancient", Year: 1994, Genre: "Action-adventure", Players: "1"},
			{Title: "Vectorman", Dev: "BlueSky", Year: 1995, Genre: "Shooter", Players: "1"},
			{Title: "Rocket Knight Adventures", Dev: "Konami", Year: 1993, Genre: "Action", Players: "1"},
			{Title: "Castlevania - Bloodlines", Dev: "Konami", Year: 1994, Genre: "Action", Players: "1-2"},
			{Title: "Ecco the Dolphin", Dev: "Novotrade", Year: 1992, Genre: "Adventure", Players: "1"},
			{Title: "ToeJam & Earl", Dev: "Johnson Voorsanger", Year: 1991, Genre: "Action", Players: "1-2"},
			{Title: "Ristar", Dev: "Sonic Team", Year: 1995, Genre: "Platform", Players: "1"},
			{Title: "Herzog Zwei", Dev: "Technosoft", Year: 1989, Genre: "Simulation", Players: "1-2"},
			{Title: "Thunder Force IV", Dev: "Technosoft", Year: 1992, Genre: "Shooter", Players: "1",
				Alts: []string{"Lightening Force"}},
			{Title: "Contra - The Hard Corps", Dev: "Konami", Year: 1994, Genre: "Shooter", Players: "1"},
			{Title: "Dynamite Headdy", Dev: "Treasure", Year: 1994, Genre: "Platform", Players: "1"},
		},
	},
	{
		dir: "psx", collection: "PlayStation", shortname: "psx",
		repo: "Sony_-_PlayStation", ext: "bin",
		controls: []string{"D-pad=move", "×=confirm", "○=cancel", "□=attack", "△=skill", "L1/R1=shoulder"},
		games: []realGame{
			{Title: "Final Fantasy VII", Dev: "Square", Year: 1997, Genre: "RPG", Players: "1",
				Multi: []string{"Disc 1", "Disc 2", "Disc 3"}},
			{Title: "Final Fantasy IX", Dev: "Square", Year: 2000, Genre: "RPG", Players: "1",
				Multi: []string{"Disc 1", "Disc 2", "Disc 3", "Disc 4"}},
			{Title: "Metal Gear Solid", Dev: "Konami", Year: 1998, Genre: "Stealth", Players: "1",
				Multi: []string{"Disc 1", "Disc 2"}},
			{Title: "Castlevania - Symphony of the Night", Dev: "Konami", Year: 1997, Genre: "Action RPG", Players: "1"},
			{Title: "Resident Evil", Dev: "Capcom", Year: 1996, Genre: "Survival horror", Players: "1"},
			{Title: "Resident Evil 2", Dev: "Capcom", Year: 1998, Genre: "Survival horror", Players: "1"},
			{Title: "Silent Hill", Dev: "Konami", Year: 1999, Genre: "Survival horror", Players: "1"},
			{Title: "Gran Turismo", Dev: "Polyphony Digital", Year: 1997, Genre: "Racing", Players: "1-2"},
			{Title: "Tekken 3", Dev: "Namco", Year: 1998, Genre: "Fighting", Players: "1-2"},
			{Title: "Crash Bandicoot", Dev: "Naughty Dog", Year: 1996, Genre: "Platform", Players: "1"},
			{Title: "Crash Bandicoot 3 - Warped", Dev: "Naughty Dog", Year: 1998, Genre: "Platform", Players: "1"},
			{Title: "Spyro the Dragon", Dev: "Insomniac", Year: 1998, Genre: "Platform", Players: "1"},
			{Title: "Ape Escape", Dev: "Sony", Year: 1999, Genre: "Platform", Players: "1"},
			{Title: "PaRappa the Rapper", Dev: "NanaOn-Sha", Year: 1996, Genre: "Rhythm", Players: "1"},
			{Title: "Vagrant Story", Dev: "Square", Year: 2000, Genre: "Action RPG", Players: "1"},
			{Title: "Xenogears", Dev: "Square", Year: 1998, Genre: "RPG", Players: "1",
				Multi: []string{"Disc 1", "Disc 2"}},
			{Title: "Suikoden II", Dev: "Konami", Year: 1999, Genre: "RPG", Players: "1"},
			{Title: "Chrono Cross", Dev: "Square", Year: 2000, Genre: "RPG", Players: "1"},
			{Title: "The Legend of Dragoon", Dev: "Sony", Year: 2000, Genre: "RPG", Players: "1",
				Multi: []string{"Disc 1", "Disc 2", "Disc 3", "Disc 4"}},
			{Title: "Tony Hawk's Pro Skater 2", Dev: "Neversoft", Year: 2000, Genre: "Sports", Players: "1-2"},
			{Title: "Dino Crisis", Dev: "Capcom", Year: 1999, Genre: "Survival horror", Players: "1"},
			{Title: "Tomb Raider II", Dev: "Core Design", Year: 1997, Genre: "Action-adventure", Players: "1"},
			{Title: "Mega Man Legends", Dev: "Capcom", Year: 1998, Genre: "Action RPG", Players: "1"},
			{Title: "MediEvil", Dev: "SCEE Cambridge", Year: 1998, Genre: "Action-adventure", Players: "1"},
			{Title: "Oddworld - Abe's Oddysee", Dev: "GT Interactive", Year: 1997, Genre: "Platform", Players: "1"},
			{Title: "Ridge Racer Type 4", Dev: "Namco", Year: 1998, Genre: "Racing", Players: "1-2"},
			{Title: "Tenchu - Stealth Assassins", Dev: "Acquire", Year: 1998, Genre: "Action", Players: "1"},
		},
	},
	{
		dir: "ps2", collection: "PlayStation 2", shortname: "ps2",
		repo: "Sony_-_PlayStation_2", ext: "iso",
		controls: []string{"Left stick=move", "×=confirm", "○=cancel", "□=attack", "△=skill", "L1/R1=shoulder"},
		games: []realGame{
			{Title: "Final Fantasy X", Dev: "Square", Year: 2001, Genre: "RPG", Players: "1"},
			{Title: "Final Fantasy XII", Dev: "Square Enix", Year: 2006, Genre: "RPG", Players: "1"},
			{Title: "Kingdom Hearts", Dev: "Square Enix", Year: 2002, Genre: "Action RPG", Players: "1"},
			{Title: "Kingdom Hearts II", Dev: "Square Enix", Year: 2005, Genre: "Action RPG", Players: "1"},
			{Title: "Metal Gear Solid 2 - Sons of Liberty", Dev: "Konami", Year: 2001, Genre: "Stealth", Players: "1"},
			{Title: "Metal Gear Solid 3 - Snake Eater", Dev: "Konami", Year: 2004, Genre: "Stealth", Players: "1"},
			{Title: "God of War", Dev: "Santa Monica Studio", Year: 2005, Genre: "Action", Players: "1"},
			{Title: "God of War II", Dev: "Santa Monica Studio", Year: 2007, Genre: "Action", Players: "1"},
			{Title: "Shadow of the Colossus", Dev: "Team Ico", Year: 2005, Genre: "Action-adventure", Players: "1"},
			{Title: "Ico", Dev: "Team Ico", Year: 2001, Genre: "Action-adventure", Players: "1"},
			{Title: "Okami", Dev: "Clover Studio", Year: 2006, Genre: "Action-adventure", Players: "1"},
			{Title: "Resident Evil 4", Dev: "Capcom", Year: 2005, Genre: "Survival horror", Players: "1"},
			{Title: "Silent Hill 2", Dev: "Konami", Year: 2001, Genre: "Survival horror", Players: "1"},
			{Title: "Devil May Cry", Dev: "Capcom", Year: 2001, Genre: "Action", Players: "1"},
			{Title: "Gran Turismo 3 A-Spec", Dev: "Polyphony Digital", Year: 2001, Genre: "Racing", Players: "1-2",
				Alts: []string{"Gran Turismo 3 A-spec"}},
			{Title: "Burnout 3 - Takedown", Dev: "EA Canada", Year: 2004, Genre: "Racing", Players: "1-2"},
			{Title: "SSX", Dev: "EA Canada", Year: 2000, Genre: "Sports", Players: "1-2"},
			{Title: "Tekken 5", Dev: "Namco", Year: 2005, Genre: "Fighting", Players: "1-2"},
			{Title: "SoulCalibur II", Dev: "Namco", Year: 2003, Genre: "Fighting", Players: "1-2"},
			{Title: "TimeSplitters 2", Dev: "Free Radical", Year: 2002, Genre: "Shooter", Players: "1-4"},
			{Title: "Jak and Daxter - The Precursor Legacy", Dev: "Naughty Dog", Year: 2001, Genre: "Platform", Players: "1"},
			{Title: "Ratchet & Clank", Dev: "Insomniac", Year: 2002, Genre: "Platform", Players: "1"},
			{Title: "Bully", Dev: "Rockstar Vancouver", Year: 2006, Genre: "Action-adventure", Players: "1"},
			{Title: "Persona 4", Dev: "Atlus", Year: 2008, Genre: "RPG", Players: "1"},
		},
	},
	{
		dir: "dreamcast", collection: "Sega Dreamcast", shortname: "dreamcast",
		repo: "Sega_-_Dreamcast", ext: "cdi",
		controls: []string{"D-pad=move", "A=attack", "B=jump", "X=guard", "Y=item"},
		games: []realGame{
			{Title: "Sonic Adventure", Dev: "Sonic Team", Year: 1998, Genre: "Platform", Players: "1"},
			{Title: "Sonic Adventure 2", Dev: "Sonic Team", Year: 2001, Genre: "Platform", Players: "1-2"},
			{Title: "Shenmue", Dev: "Sega AM2", Year: 1999, Genre: "Action-adventure", Players: "1"},
			{Title: "Crazy Taxi", Dev: "Hitmaker", Year: 1999, Genre: "Racing", Players: "1-2"},
			{Title: "Crazy Taxi 2", Dev: "Hitmaker", Year: 2001, Genre: "Racing", Players: "1-2"},
			{Title: "SoulCalibur", Dev: "Project Soul", Year: 1999, Genre: "Fighting", Players: "1-2"},
			{Title: "Power Stone", Dev: "Capcom", Year: 1999, Genre: "Fighting", Players: "1-4"},
			{Title: "Marvel vs. Capcom 2 - New Age of Heroes", Dev: "Capcom", Year: 2000, Genre: "Fighting", Players: "1-2"},
			{Title: "Street Fighter III - Third Strike", Dev: "Capcom", Year: 2000, Genre: "Fighting", Players: "1-2"},
			{Title: "Ikaruga", Dev: "Treasure", Year: 2001, Genre: "Shooter", Players: "1-2"},
			{Title: "Rez", Dev: "United Game Artists", Year: 2001, Genre: "Shooter", Players: "1"},
			{Title: "Skies of Arcadia", Dev: "Overworks", Year: 2000, Genre: "RPG", Players: "1"},
			{Title: "Phantasy Star Online", Dev: "Sonic Team", Year: 2000, Genre: "RPG", Players: "1-4"},
			{Title: "Grandia II", Dev: "Game Arts", Year: 2000, Genre: "RPG", Players: "1"},
			{Title: "Resident Evil - Code - Veronica", Dev: "Capcom", Year: 2000, Genre: "Survival horror", Players: "1"},
			{Title: "The House of the Dead 2", Dev: "Sega", Year: 1999, Genre: "Shooter", Players: "1-2"},
			{Title: "Virtua Tennis", Dev: "Sega", Year: 1999, Genre: "Sports", Players: "1-4"},
			{Title: "Jet Grind Radio", Dev: "Smilebit", Year: 2000, Genre: "Action", Players: "1",
				Alts: []string{"Jet Set Radio"}},
		},
	},
	{
		dir: "arcade", collection: "Arcade", shortname: "arcade",
		repo: "FBNeo_-_Arcade_Games", ext: "zip",
		controls: []string{"Joystick=move", "A=light attack", "B=heavy attack", "C=special", "Start=coin"},
		games: []realGame{
			{Title: "Metal Slug - Super Vehicle-001", Dev: "Nazca", Year: 1996, Genre: "Shooter", Players: "1-2"},
			{Title: "The King of Fighters '97", Dev: "SNK", Year: 1997, Genre: "Fighting", Players: "1-2"},
			{Title: "The King of Fighters '98", Dev: "SNK", Year: 1998, Genre: "Fighting", Players: "1-2"},
			{Title: "Street Fighter II' - Champion Edition", Dev: "Capcom", Year: 1992, Genre: "Fighting", Players: "1-2"},
			{Title: "Street Fighter III - New Generation", Dev: "Capcom", Year: 1997, Genre: "Fighting", Players: "1-2"},
			{Title: "Puzzle Bobble", Dev: "Taito", Year: 1994, Genre: "Puzzle", Players: "1-2"},
			{Title: "DoDonPachi", Dev: "Cave", Year: 1997, Genre: "Shooter", Players: "1"},
			{Title: "DonPachi", Dev: "Cave", Year: 1995, Genre: "Shooter", Players: "1"},
			{Title: "1942", Dev: "Capcom", Year: 1984, Genre: "Shooter", Players: "1"},
			{Title: "1943 - The Battle of Midway", Dev: "Capcom", Year: 1987, Genre: "Shooter", Players: "1"},
			{Title: "Final Fight", Dev: "Capcom", Year: 1989, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Captain Commando", Dev: "Capcom", Year: 1991, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Knights of the Round", Dev: "Capcom", Year: 1991, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Snow Bros. - Nick & Tom", Dev: "Toaplan", Year: 1990, Genre: "Platform", Players: "1-2"},
			{Title: "Pang", Dev: "Capcom", Year: 1989, Genre: "Shooter", Players: "1-2",
				Alts: []string{"Buster Bros"}},
			{Title: "Double Dragon", Dev: "Technos Japan", Year: 1987, Genre: "Beat'em up", Players: "1-2"},
			{Title: "Galaga", Dev: "Namco", Year: 1981, Genre: "Shooter", Players: "1-2"},
			{Title: "Pac-Man", Dev: "Namco", Year: 1980, Genre: "Puzzle", Players: "1-2"},
			{Title: "Art of Fighting", Dev: "SNK", Year: 1992, Genre: "Fighting", Players: "1-2"},
			{Title: "Samurai Shodown", Dev: "SNK", Year: 1993, Genre: "Fighting", Players: "1-2"},
			{Title: "Windjammers", Dev: "Data East", Year: 1994, Genre: "Sports", Players: "1-2"},
		},
	},
}

var notes = []string{
	"Weekend pick.", "Pure childhood.", "Still feels great today.",
	"Finished it three times.", "Party killer app.", "Brutal difficulty, beware.",
	"Worth replaying.", "Reads even better with a translated blurb.",
}

var para2Pool = []string{
	"Graphics and game feel were top-tier for its era; the soundtrack especially holds up.",
	"Clever level design with tons of hidden content.",
	"A fair difficulty curve that beginners can still enjoy.",
	"The local co-op mode is where the real fun lives.",
}

var para3Pool = []string{
	"Library note: the ROM here is a placeholder file for launcher testing.",
	"Library note: the cover art is generated by this tool.",
	"Library note: this blurb is filler that demonstrates the self-declaration format.",
}

// ---- Thumbnail source -------------------------------------------------------

const rawBase = "https://raw.githubusercontent.com/libretro-thumbnails/"

type thumbIndex struct {
	snaps, boxes, titles map[string]string // lowercased stem → repo path
	keys                 []string          // sorted stems (prefix fallback)
}

// fetchTree lists one platform repository without hitting the GitHub API:
// a partial git clone (blob:none + no-checkout) is cached in .thumbcache/<repo>
// and `git ls-tree` provides the full file list. Repeat runs cost zero network.
func fetchTree(repo string) (*thumbIndex, error) {
	cacheDir := filepath.Join(".thumbcache", repo)
	if _, err := os.Stat(filepath.Join(cacheDir, ".git")); err != nil {
		if err := os.MkdirAll(filepath.Dir(cacheDir), 0o755); err != nil {
			return nil, err
		}
		clone := exec.Command("git", "clone", "--depth", "1", "--filter=blob:none",
			"--no-checkout", "--single-branch",
			"https://github.com/libretro-thumbnails/"+repo+".git", cacheDir)
		if out, err := clone.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("git clone %s: %v: %s", repo, err,
				strings.TrimSpace(string(out)))
		}
	}
	out, err := exec.Command("git", "-C", cacheDir, "ls-tree", "-r", "--name-only", "HEAD").Output()
	if err != nil {
		return nil, err
	}
	idx := &thumbIndex{
		snaps:  map[string]string{},
		boxes:  map[string]string{},
		titles: map[string]string{},
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.HasSuffix(line, ".png") {
			continue
		}
		dir, file := filepath.Split(line)
		stem := strings.ToLower(strings.TrimSuffix(file, ".png"))
		switch filepath.ToSlash(strings.Trim(dir, "/")) {
		case "Named_Snaps":
			idx.snaps[stem] = line
		case "Named_Boxarts":
			idx.boxes[stem] = line
		case "Named_Titles":
			idx.titles[stem] = line
		}
	}
	for k := range idx.snaps {
		idx.keys = append(idx.keys, k)
	}
	sort.Strings(idx.keys)
	return idx, nil
}

// junk reports whether a prefix-fallback hit is a hack / pirate variant.
func junk(name string) bool {
	return strings.Contains(name, "[") ||
		strings.Contains(name, "(pirate)") ||
		strings.Contains(name, "(demo)") ||
		strings.Contains(name, "(aftermarket)")
}

// match finds the best stem for a game: exact → region variants → prefix.
func (t *thumbIndex) match(stem string, alts []string) (string, bool) {
	cands := append([]string{strings.ToLower(stem)}, alts...)
	expanded := append([]string{}, cands...)
	regions := []string{"USA", "World", "Europe", "Japan"}
	for _, c := range cands {
		for _, r := range regions {
			expanded = append(expanded, strings.ToLower(c+" ("+r+")"))
		}
	}
	for _, c := range expanded {
		if _, ok := t.snaps[c]; ok {
			return c, true
		}
	}
	for _, c := range expanded {
		i := sort.SearchStrings(t.keys, c)
		for ; i < len(t.keys) && strings.HasPrefix(t.keys[i], c); i++ {
			if !junk(t.keys[i]) {
				return t.keys[i], true
			}
		}
	}
	return "", false
}

// ---- Download ----------------------------------------------------------------

var httpClient = &http.Client{}

func downloadResized(url, dest string, maxW int) error {
	if _, err := os.Stat(dest); err == nil {
		return nil // idempotent: already present
	}
	resp, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	src, _, err := image.Decode(resp.Body)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, resizeNN(src, maxW))
}

func resizeNN(src image.Image, maxW int) image.Image {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= maxW {
		return src
	}
	dw, dh := maxW, sh*maxW/sw
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := b.Min.Y + y*sh/dh
		for x := 0; x < dw; x++ {
			sx := b.Min.X + x*sw/dw
			dst.Set(x, y, src.At(b.Min.X+sx, sy))
		}
	}
	return dst
}

// ---- Placeholder art fallback ------------------------------------------------

func seedFrom(s string) int64 {
	var h int64 = 88172645463325252
	for i := 0; i < len(s); i++ {
		h = (h ^ int64(s[i])) * 0x100000001b3
	}
	return h
}

func fill(img *image.RGBA, c color.RGBA) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

func shade(c color.RGBA, d int) color.RGBA {
	clamp := func(v uint8) uint8 {
		n := int(v) + d
		if n < 0 {
			n = 0
		}
		if n > 255 {
			n = 255
		}
		return uint8(n)
	}
	return color.RGBA{clamp(c.R), clamp(c.G), clamp(c.B), 255}
}

func placeholderCover(path string, w, h int, rng *rand.Rand) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	base := color.RGBA{uint8(40 + rng.Intn(180)), uint8(40 + rng.Intn(180)), uint8(40 + rng.Intn(180)), 255}
	fill(img, base)
	for band := 0; band < 4; band++ {
		c := shade(base, band*20-30)
		x0 := band * w / 5
		for x := x0; x < x0+w/9 && x < w; x++ {
			for y := 0; y < h; y++ {
				img.Set(x, y, c)
			}
		}
	}
	cx, cy, r := w/2, h/3, w/5
	ring := shade(base, 70)
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if x < 0 || y < 0 || x >= w || y >= h {
				continue
			}
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 <= r*r && d2 >= (r-6)*(r-6) {
				img.Set(x, y, ring)
			}
		}
	}
	writeImage(path, img)
}

// ---- Metadata and file output --------------------------------------------------

func slugify(s string) string {
	var b strings.Builder
	last := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			last = false
		} else if !last {
			b.WriteByte('-')
			last = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func writeROM(dir, name string) {
	data := []byte("MOCK ROM DATA — placeholder file generated by genmock; contains no real game data.\n")
	must(os.WriteFile(filepath.Join(dir, name), data, 0o644))
}

func writeImage(path string, img image.Image) {
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(png.Encode(f, img))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

type stats struct {
	games, real, fallback int
}

func genPlatform(root string, p platformSpec, maxW int, workers int, rng *rand.Rand) stats {
	dir := filepath.Join(root, p.dir)
	must(os.MkdirAll(dir, 0o755))

	idx, err := fetchTree(p.repo)
	if err != nil {
		fmt.Printf("  ⚠ %s: thumbnail index unavailable (%v); using placeholder covers\n", p.shortname, err)
		idx = &thumbIndex{snaps: map[string]string{}, boxes: map[string]string{}, titles: map[string]string{}}
	}

	type job struct{ url, dest string }
	var jobs []job
	var b strings.Builder
	st := stats{}

	b.WriteString("# Generated by cmd/genmock — a mock library for launcher testing.\n")
	b.WriteString("# ROMs are placeholder files; titles and info are real; covers and screenshots\n")
	b.WriteString("# come from the public libretro-thumbnails repository (local testing only).\n\n")
	b.WriteString("collection: " + p.collection + "\n")
	b.WriteString("shortname: " + p.shortname + "\n")
	b.WriteString("extension: " + p.ext + "\n")
	b.WriteString("launch: echo launching {file.basename}\n")
	b.WriteString("summary: Mock entries for " + p.collection + ", used to exercise the full launcher pipeline.\n\n")

	for _, g := range p.games {
		slug := slugify(g.Title)
		b.WriteString("game: " + g.Title + "\n")
		if g.Multi != nil {
			b.WriteString("files:\n")
			for _, d := range g.Multi {
				b.WriteString("  " + slug + "-" + strings.ToLower(strings.ReplaceAll(d, " ", "-")) + ".bin\n")
			}
		} else {
			b.WriteString("file: " + slug + "." + p.ext + "\n")
		}
		b.WriteString("developer: " + g.Dev + "\n")
		b.WriteString("genre: " + g.Genre + "\n")
		b.WriteString("players: " + g.Players + "\n")
		b.WriteString(fmt.Sprintf("release: %04d-%02d-%02d\n", g.Year, 1+rng.Intn(12), 1+rng.Intn(28)))
		b.WriteString("rating: " + strconv.Itoa(55+rng.Intn(44)) + "%\n")
		b.WriteString("slug: " + slug + "\n")
		b.WriteString("summary: " + g.Title + " (" + strconv.Itoa(g.Year) + ") — " + g.Genre + " entry from the mock library.\n")
		b.WriteString("description: " + g.Title + " was made by " + g.Dev + " in " + strconv.Itoa(g.Year) + ". This mock entry exercises the launcher pipeline.\n")
		b.WriteString("  The ROM is a placeholder; the info and media are real.\n")
		b.WriteString("  .\n")
		b.WriteString("  Control hints and the personal blurb live in x- fields below, ready for themes to read.\n")
		b.WriteString("x-charlie-note: " + notes[rng.Intn(len(notes))] + "\n")
		b.WriteString("x-media-source: libretro-thumbnails\n")
		b.WriteString("x-controls:\n")
		for _, c := range p.controls {
			b.WriteString("  " + c + "\n")
		}
		b.WriteString("\n")
		st.games++

		mediaDir := filepath.Join(dir, "media", slug)
		if g.Multi != nil {
			mediaDir = filepath.Join(dir, "media", g.Title) // multi-disc matches by title key
			for _, d := range g.Multi {
				writeROM(dir, slug+"-"+strings.ToLower(strings.ReplaceAll(d, " ", "-"))+".bin")
			}
		} else {
			writeROM(dir, slug+"."+p.ext)
		}

		if stem, ok := idx.match(g.Title, g.Alts); ok {
			st.real++
			if box, ok := idx.boxes[stem]; ok {
				jobs = append(jobs, job{rawBase + p.repo + "/master/" + box, filepath.Join(mediaDir, "box_front.png")})
			}
			if snap, ok := idx.snaps[stem]; ok {
				jobs = append(jobs, job{rawBase + p.repo + "/master/" + snap, filepath.Join(mediaDir, "screenshot01.png")})
			}
			if title, ok := idx.titles[stem]; ok {
				jobs = append(jobs, job{rawBase + p.repo + "/master/" + title, filepath.Join(mediaDir, "screenshot02.png")})
			}
		} else {
			st.fallback++
			dest := filepath.Join(mediaDir, "box_front.png")
			if _, err := os.Stat(dest); err != nil { // idempotent: never overwrite existing art
				placeholderCover(dest, 300, 420, rng)
			}
		}
	}

	// A second collection inside the NES directory demonstrates multi-membership.
	if p.shortname == "nes" {
		b.WriteString("collection: Couch Classics\n")
		b.WriteString("summary: Local-multiplayer picks from the NES shelf.\n")
		b.WriteString("files:\n")
		n := 0
		for _, g := range p.games {
			if strings.Contains(g.Players, "2") {
				b.WriteString("  " + slugify(g.Title) + ".nes\n")
				n++
				if n >= 10 {
					break
				}
			}
		}
	}

	must(os.WriteFile(filepath.Join(dir, "metadata.pegasus.txt"), []byte(b.String()), 0o644))

	// Concurrent downloads
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures int
	for _, j := range jobs {
		j := j
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := downloadResized(j.url, j.dest, maxW); err != nil {
				mu.Lock()
				failures++
				mu.Unlock()
				os.Remove(j.dest)
			}
		}()
	}
	wg.Wait()
	if failures > 0 {
		fmt.Printf("  ⚠ %s: %d image downloads failed (those games end up without art)\n", p.shortname, failures)
	}
	return st
}

var workers = flag.Int("workers", 8, "concurrent downloads")
var maxW = flag.Int("maxw", 360, "max thumbnail width in pixels")

func main() {
	out := flag.String("out", "mocklib", "output directory")
	flag.Parse()

	rng := rand.New(rand.NewSource(20261222))
	total := stats{}
	fmt.Println("Generating a mock library (placeholder ROMs / real info / media from libretro-thumbnails)...")

	// The intentionally-missing entries go into one dedicated file in the
	// alphabetically-first platform directory, named so it is parsed before
	// any collection declaration — the ghost games stay parentless and only
	// demonstrate the scanner's missing-file handling.
	var dirs []string
	for _, p := range platforms {
		dirs = append(dirs, p.dir)
	}
	sort.Strings(dirs)
	ghostDir := filepath.Join(*out, dirs[0])
	var gb strings.Builder
	gb.WriteString("# Intentionally missing entries: exercise the scanner's missing-file flag.\n\n")
	for _, p := range platforms {
		g := "ghost-" + p.shortname + "-entry"
		gb.WriteString("game: [missing] " + g + "\n")
		gb.WriteString("file: " + g + ".rom\n\n")
	}
	must(os.MkdirAll(ghostDir, 0o755))
	must(os.WriteFile(filepath.Join(ghostDir, "0-missing.metadata.pegasus.txt"), []byte(gb.String()), 0o644))

	for _, p := range platforms {
		st := genPlatform(*out, p, *maxW, *workers, rng)
		total.games += st.games
		total.real += st.real
		total.fallback += st.fallback
		fmt.Printf("%-10s %3d games | real media %3d | placeholder %3d\n",
			p.shortname, st.games, st.real, st.fallback)
	}
	fmt.Printf("Done: %d games (%d with real media / %d placeholder) → %s\n",
		total.games, total.real, total.fallback, *out)
}
