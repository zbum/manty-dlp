package detector

import (
	"sort"
	"sync"

	"manty-dlp/config"
	"manty-dlp/detector/patterns"
	"manty-dlp/models"
)

// Detector is the main PII detection engine
type Detector struct {
	config         *config.DetectorConfig
	koreanMatcher  *patterns.KoreanPatternMatcher
	globalMatcher  *patterns.GlobalPatternMatcher
	mu             sync.RWMutex
}

// NewDetector creates a new PII detector
func NewDetector(cfg *config.DetectorConfig) *Detector {
	return &Detector{
		config:        cfg,
		koreanMatcher: patterns.NewKoreanPatternMatcher(),
		globalMatcher: patterns.NewGlobalPatternMatcher(),
	}
}

// Scan scans the given text for PII
func (d *Detector) Scan(text string) *models.ScanResult {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var allResults []models.DetectionResult

	// Use goroutines for parallel detection
	var wg sync.WaitGroup
	resultsChan := make(chan []models.DetectionResult, 2)

	if d.config.EnableKoreanPII {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results := d.koreanMatcher.DetectAll(text)
			resultsChan <- results
		}()
	}

	if d.config.EnableGlobalPII {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results := d.globalMatcher.DetectAll(text)
			resultsChan <- results
		}()
	}

	// Close channel when all goroutines are done
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	for results := range resultsChan {
		allResults = append(allResults, results...)
	}

	// Filter by confidence threshold
	filteredResults := filterByConfidence(allResults, d.config.MinConfidence)

	// Remove duplicates and overlapping detections
	uniqueResults := removeDuplicates(filteredResults)

	// Sort by position
	sort.Slice(uniqueResults, func(i, j int) bool {
		return uniqueResults[i].Position.Start < uniqueResults[j].Position.Start
	})

	return &models.ScanResult{
		Found:   len(uniqueResults) > 0,
		Count:   len(uniqueResults),
		Results: uniqueResults,
	}
}

// ScanWithOptions scans with specific options
func (d *Detector) ScanWithOptions(text string, options *models.ScanOptions) *models.ScanResult {
	result := d.Scan(text)

	if options == nil {
		return result
	}

	// Filter by enabled types
	if len(options.EnabledTypes) > 0 {
		enabledMap := make(map[models.PIIType]bool)
		for _, t := range options.EnabledTypes {
			enabledMap[t] = true
		}
		var filtered []models.DetectionResult
		for _, r := range result.Results {
			if enabledMap[r.Type] {
				filtered = append(filtered, r)
			}
		}
		result.Results = filtered
		result.Count = len(filtered)
		result.Found = len(filtered) > 0
	}

	// Filter by disabled types
	if len(options.DisabledTypes) > 0 {
		disabledMap := make(map[models.PIIType]bool)
		for _, t := range options.DisabledTypes {
			disabledMap[t] = true
		}
		var filtered []models.DetectionResult
		for _, r := range result.Results {
			if !disabledMap[r.Type] {
				filtered = append(filtered, r)
			}
		}
		result.Results = filtered
		result.Count = len(filtered)
		result.Found = len(filtered) > 0
	}

	// Add context if requested
	if options.IncludeContext {
		contextLen := options.ContextLength
		if contextLen == 0 {
			contextLen = 50
		}
		for i := range result.Results {
			result.Results[i].Context = extractContext(text, result.Results[i].Position, contextLen)
		}
	}

	return result
}

// filterByConfidence filters results by minimum confidence
func filterByConfidence(results []models.DetectionResult, minConfidence float64) []models.DetectionResult {
	var filtered []models.DetectionResult
	for _, r := range results {
		if r.Confidence >= minConfidence {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// removeDuplicates removes duplicate and overlapping detections
func removeDuplicates(results []models.DetectionResult) []models.DetectionResult {
	if len(results) == 0 {
		return results
	}

	// Sort by position
	sort.Slice(results, func(i, j int) bool {
		return results[i].Position.Start < results[j].Position.Start
	})

	var unique []models.DetectionResult
	seen := make(map[string]bool)

	for _, r := range results {
		key := r.Value
		if seen[key] {
			continue
		}

		// Check for overlapping with higher confidence results
		overlaps := false
		for _, u := range unique {
			if isOverlapping(r.Position, u.Position) {
				if u.Confidence > r.Confidence {
					overlaps = true
					break
				}
			}
		}

		if !overlaps {
			seen[key] = true
			unique = append(unique, r)
		}
	}

	return unique
}

// isOverlapping checks if two positions overlap
func isOverlapping(a, b models.Position) bool {
	return a.Start < b.End && b.Start < a.End
}

// extractContext extracts surrounding text context
func extractContext(text string, pos models.Position, length int) string {
	start := pos.Start - length
	if start < 0 {
		start = 0
	}

	end := pos.End + length
	if end > len(text) {
		end = len(text)
	}

	return text[start:end]
}
