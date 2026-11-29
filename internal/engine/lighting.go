package engine

import (
	"math"
)

// Light represents a light source in 3D space
type Light struct {
	Position  Point   // Position in world space
	Color     Color   // Light color
	Intensity float64 // Light intensity (0.0 to 1.0+)
	IsEnabled bool    // Whether this light is active
}

// LightingSystem manages all lights and performs lighting calculations
type LightingSystem struct {
	Lights           []*Light
	AmbientLight     Color   // Global ambient light color
	AmbientIntensity float64 // Global ambient intensity
	Camera           *Camera // Reference to camera for view-dependent calculations
	UseBlinnPhong    bool    // Use Blinn-Phong instead of Phong
}

type LightingCache struct {
	cache map[cacheKey]Color
}

type cacheKey struct {
	x, y, z    int // Quantized world position
	normalHash uint64
}

// NewLight creates a new light source
func NewLight(x, y, z float64, color Color, intensity float64) *Light {
	return &Light{
		Position:  Point{X: x, Y: y, Z: z},
		Color:     color,
		Intensity: intensity,
		IsEnabled: true,
	}
}

func NewWireframeMaterial(color Color) Material {
	m := NewMaterial()
	m.Wireframe = true
	m.WireframeColor = color
	return m
}

// NewLightingSystem creates a new lighting system
func NewLightingSystem(camera *Camera) *LightingSystem {
	return &LightingSystem{
		Lights:           make([]*Light, 0),
		AmbientLight:     Color{30, 30, 40}, // Slight blue ambient
		AmbientIntensity: 0.15,
		Camera:           camera,
		UseBlinnPhong:    true,
	}
}

// AddLight adds a light to the system
func (ls *LightingSystem) AddLight(light *Light) {
	ls.Lights = append(ls.Lights, light)
}

// SetCamera updates the camera reference
func (ls *LightingSystem) SetCamera(camera *Camera) {
	ls.Camera = camera
}

// FaceLighting holds standard material and lighting terms shared by a flat face.
type FaceLighting struct {
	normal                       Point
	ambientR, ambientG, ambientB float64
	diffuse, specular            Color
	shininess, specularStrength  float64
}

// PrepareFaceLighting snapshots the position-independent inputs for a draw.
func (ls *LightingSystem) PrepareFaceLighting(normal Point, material IMaterial, ambientOcclusion float64) FaceLighting {
	ao := min(1, max(0, ambientOcclusion))
	ambient := material.GetAmbientStrength()
	nx, ny, nz := NormalizeVector(normal.X, normal.Y, normal.Z)
	return FaceLighting{
		normal:           Point{nx, ny, nz},
		ambientR:         float64(ls.AmbientLight.R) * ls.AmbientIntensity * ambient * ao,
		ambientG:         float64(ls.AmbientLight.G) * ls.AmbientIntensity * ambient * ao,
		ambientB:         float64(ls.AmbientLight.B) * ls.AmbientIntensity * ambient * ao,
		diffuse:          material.GetDiffuseColor(0, 0),
		specular:         material.GetSpecularColor(),
		shininess:        material.GetShininess(),
		specularStrength: material.GetSpecularStrength(),
	}
}

// CalculateLighting evaluates standard lighting at a single point.
func (ls *LightingSystem) CalculateLighting(surfacePoint, normal Point, material IMaterial, ambientOcclusion float64) Color {
	face := ls.PrepareFaceLighting(normal, material, ambientOcclusion)
	return ls.LightPoint(surfacePoint, &face)
}

// LightPoint evaluates the position-dependent terms of Phong or Blinn-Phong lighting.
func (ls *LightingSystem) LightPoint(surfacePoint Point, face *FaceLighting) Color {
	totalR, totalG, totalB := face.ambientR, face.ambientG, face.ambientB
	nx, ny, nz := face.normal.X, face.normal.Y, face.normal.Z

	// Calculate view direction (from surface to camera)
	var viewDirX, viewDirY, viewDirZ float64
	if ls.Camera != nil {
		viewDirX, viewDirY, viewDirZ = ls.Camera.GetViewDirection(surfacePoint)
	} else {
		// Fallback if no camera is set
		viewDirX = 0.0 - surfacePoint.X
		viewDirY = 0.0 - surfacePoint.Y
		viewDirZ = DEFAULT_CAMERA_Z - surfacePoint.Z
		viewDirX, viewDirY, viewDirZ = NormalizeVector(viewDirX, viewDirY, viewDirZ)
	}

	// Accumulate contributions from each light
	for _, light := range ls.Lights {
		if !light.IsEnabled {
			continue
		}

		// Light direction (from surface to light)
		lightDirX := light.Position.X - surfacePoint.X
		lightDirY := light.Position.Y - surfacePoint.Y
		lightDirZ := light.Position.Z - surfacePoint.Z

		// Calculate distance for attenuation
		distance := math.Sqrt(lightDirX*lightDirX + lightDirY*lightDirY + lightDirZ*lightDirZ)

		// Prevent division by zero
		if distance < 0.001 {
			distance = 0.001
		}

		lightDirX, lightDirY, lightDirZ = NormalizeVector(lightDirX, lightDirY, lightDirZ)

		// --- DIFFUSE COMPONENT (Lambertian) ---
		diffuseIntensity := DotProduct(nx, ny, nz, lightDirX, lightDirY, lightDirZ)

		// Clamp to positive values (surface facing light)
		if diffuseIntensity < 0 {
			diffuseIntensity = 0
		}

		// Apply light attenuation (inverse square law)
		attenuation := 1.0 / (ATTENUATION_CONSTANT + ATTENUATION_LINEAR*distance + ATTENUATION_QUADRATIC*distance*distance)

		// Clamp attenuation to reasonable range
		if attenuation > 1.0 {
			attenuation = 1.0
		}
		if attenuation < 0 {
			attenuation = 0
		}

		diffuseIntensity *= light.Intensity * attenuation

		// Add diffuse contribution
		diffuseColor := face.diffuse
		diffuseR := diffuseIntensity * float64(diffuseColor.R) * float64(light.Color.R) / 255.0
		diffuseG := diffuseIntensity * float64(diffuseColor.G) * float64(light.Color.G) / 255.0
		diffuseB := diffuseIntensity * float64(diffuseColor.B) * float64(light.Color.B) / 255.0

		totalR += diffuseR
		totalG += diffuseG
		totalB += diffuseB

		// --- SPECULAR COMPONENT (Phong or Blinn-Phong) ---
		var specularIntensity float64

		if ls.UseBlinnPhong {
			// Blinn-Phong: use halfway vector
			halfwayX := lightDirX + viewDirX
			halfwayY := lightDirY + viewDirY
			halfwayZ := lightDirZ + viewDirZ
			halfwayX, halfwayY, halfwayZ = NormalizeVector(halfwayX, halfwayY, halfwayZ)

			specularIntensity = DotProduct(nx, ny, nz, halfwayX, halfwayY, halfwayZ)
		} else {
			// Phong: use reflection vector
			// R = 2(N·L)N - L
			nDotL := DotProduct(nx, ny, nz, lightDirX, lightDirY, lightDirZ)
			reflectX := 2*nDotL*nx - lightDirX
			reflectY := 2*nDotL*ny - lightDirY
			reflectZ := 2*nDotL*nz - lightDirZ

			specularIntensity = DotProduct(reflectX, reflectY, reflectZ, viewDirX, viewDirY, viewDirZ)
		}

		// Clamp specular to positive values
		if specularIntensity < 0 {
			specularIntensity = 0
		}

		// Apply shininess (specular exponent)
		specularIntensity = specularPower(specularIntensity, face.shininess)
		specularIntensity *= face.specularStrength * light.Intensity * attenuation

		// Additional clamp to prevent over-bright specular
		if specularIntensity > 1.0 {
			specularIntensity = 1.0
		}

		// Add specular contribution
		specularColor := face.specular
		specularR := specularIntensity * float64(specularColor.R) * float64(light.Color.R) / 255.0
		specularG := specularIntensity * float64(specularColor.G) * float64(light.Color.G) / 255.0
		specularB := specularIntensity * float64(specularColor.B) * float64(light.Color.B) / 255.0

		totalR += specularR
		totalG += specularG
		totalB += specularB
	}

	// Clamp final values to valid color range [0, 255]
	if totalR < 0 {
		totalR = 0
	}
	if totalR > 255 {
		totalR = 255
	}

	if totalG < 0 {
		totalG = 0
	}
	if totalG > 255 {
		totalG = 255
	}

	if totalB < 0 {
		totalB = 0
	}
	if totalB > 255 {
		totalB = 255
	}

	return Color{
		R: uint8(totalR),
		G: uint8(totalG),
		B: uint8(totalB),
	}
}

// specularPower evaluates common material exponents by repeated squaring.
// Arbitrary authored exponents retain math.Pow semantics.
func specularPower(value, exponent float64) float64 {
	switch exponent {
	case 256:
		value *= value
		fallthrough
	case 128:
		value *= value
		fallthrough
	case 64:
		value *= value
		fallthrough
	case 32:
		value *= value
		fallthrough
	case 16:
		value *= value
		fallthrough
	case 8:
		value *= value
		fallthrough
	case 4:
		value *= value
		fallthrough
	case 2:
		return value * value
	default:
		return math.Pow(value, exponent)
	}
}

// CalculateSimpleAO calculates a simple ambient occlusion term
// based on the angle between the normal and "up" direction
// This is a very simplified approximation - real AO would require ray tracing
func CalculateSimpleAO(normal Point) float64 {
	// Surfaces facing up get more ambient light, surfaces in crevices get less
	nx, ny, nz := NormalizeVector(normal.X, normal.Y, normal.Z)

	// Up vector
	upX, upY, upZ := 0.0, 1.0, 0.0

	// How much does this surface face up?
	upFacing := DotProduct(nx, ny, nz, upX, upY, upZ)

	// Map from [-1, 1] to [AO_MIN, AO_MAX] so we don't get completely black
	ao := AO_MIN + (AO_MAX-AO_MIN)*((upFacing+1.0)/2.0)

	return ao
}

// RotateLight rotates a light around an axis (for animated lights)
func (l *Light) Rotate(axis byte, angle float64) {
	l.Position.Rotate(axis, angle)
}

func (lc *LightingCache) GetOrCalculate(
	pos Point,
	normal Point,
	material IMaterial,
	ao float64,
	ls *LightingSystem,
) Color {
	// Quantize position to grid (e.g., 1-unit grid)
	key := cacheKey{
		x:          int(pos.X),
		y:          int(pos.Y),
		z:          int(pos.Z),
		normalHash: hashNormal(normal),
	}

	if cached, ok := lc.cache[key]; ok {
		return cached
	}

	color := ls.CalculateLighting(pos, normal, material, ao)
	lc.cache[key] = color
	return color
}

func hashNormal(n Point) uint64 {
	// Simple hash for normal direction (quantized to 8 bits per component)
	nx := uint64(int((n.X + 1.0) * 127.5))
	ny := uint64(int((n.Y + 1.0) * 127.5))
	nz := uint64(int((n.Z + 1.0) * 127.5))
	return (nx << 16) | (ny << 8) | nz
}
