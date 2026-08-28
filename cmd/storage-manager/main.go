package main

import (
	"fmt"
	"os"

	"github.com/Samar2170/storage-manager/cleaner"
	"github.com/Samar2170/storage-manager/organizer"
	"github.com/Samar2170/storage-manager/utils"

	"github.com/akamensky/argparse"
)

func main() {
	parser := argparse.NewParser("storage-manager", "simple storage tools")
	sizeInfoCmd := parser.NewCommand("size-info", "Get size info of a directory")
	folder := sizeInfoCmd.String("F", "folder", &argparse.Options{Required: true})
	checkcleanupCmd := parser.NewCommand("check-cleanup", "Clean up unnecessary files")
	cleanupFolder := checkcleanupCmd.String("F", "folder", &argparse.Options{Required: true})
	showFull := sizeInfoCmd.Flag("S", "show-full", &argparse.Options{Required: false, Help: "Show full breakdown of directory sizes"})

	cleanupCmd := parser.NewCommand("cleanup", "Clean up unnecessary files")

	metadataCmd := parser.NewCommand("metadata", "Read metadata of a file")
	metadataFile := metadataCmd.String("F", "file", &argparse.Options{Required: true})
	metadataCategory := metadataCmd.Flag("V", "video", &argparse.Options{Required: false, Help: "Read video metadata"})

	organizeCmd := parser.NewCommand("organize-photos", "Organize photos into folders based on location, camera, and orientation")
	organizeSource := organizeCmd.String("S", "source", &argparse.Options{Required: true, Help: "Source folder containing photos"})
	organizeDest := organizeCmd.String("D", "dest", &argparse.Options{Required: true, Help: "Destination folder to copy organized photos"})
	organizeLevel := organizeCmd.String("L", "level", &argparse.Options{Required: false, Help: "Level of organization"})

	fmt.Println(*folder)
	err := parser.Parse(os.Args)
	if err != nil {
		fmt.Println(parser.Usage(err))
		return
	}
	switch {
	case sizeInfoCmd.Happened():
		breakdown, err := utils.GetDirSizeBreakdown(*folder, *showFull)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Print(breakdown)
	case checkcleanupCmd.Happened():
		err := cleaner.CheckCleanup(*cleanupFolder)
		if err != nil {
			fmt.Println(err)
			return
		}
	case cleanupCmd.Happened():
		cleaner.Cleanup()

	case metadataCmd.Happened():
		if *metadataCategory {
			vmd, err := organizer.GetVideoMetadata(*metadataFile)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(vmd)
		} else {
			imd, err := organizer.ReadMetadata(*metadataFile)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(imd)
		}
	case organizeCmd.Happened():
		organizeLevel := *organizeLevel
		filterArgs := parseFilterArgs(organizeLevel)
		err := organizer.OrganizePhotos(*organizeSource, *organizeDest, filterArgs)
		if err != nil {
			fmt.Println("Error organizing photos:", err)
			return
		}
		fmt.Println("Successfully organized photos.")
	default:
		fmt.Println(parser.Usage(nil))
	}
}

func parseFilterArgs(organizeLevel string) organizer.AnalyzePhotoFilterArgs {
	if len(organizeLevel) == 0 {
		return organizer.AnalyzePhotoFilterArgs{
			Location:    true,
			Camera:      true,
			Orientation: true,
		}
	}
	if organizeLevel == "location" {
		return organizer.AnalyzePhotoFilterArgs{
			Location: true,
		}
	} else if organizeLevel == "camera" {
		return organizer.AnalyzePhotoFilterArgs{
			Camera: true,
		}
	} else if organizeLevel == "orientation" {
		return organizer.AnalyzePhotoFilterArgs{
			Orientation: true,
		}
	}
	var filterArgs organizer.AnalyzePhotoFilterArgs
	for _, level := range organizeLevel {
		if level == 'l' {
			filterArgs.Location = true
		} else if level == 'c' {
			filterArgs.Camera = true
		} else if level == 'o' {
			filterArgs.Orientation = true
		}
	}
	return filterArgs
}
