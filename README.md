# gort

A simple raytracer written in Go.

## Usage

```bash
# Render an image to out/image.png
just run

# Run tests
just test

# Run benchmarks
just bench

# Save the current out/image.png to samples/<name>
just sample <name>
```

## Samples

### Our First World
![Our First World](samples/our_first_world.png)

---

### Our Antialiased World
![Our Antialiased World](samples/our_antialiased_world.png)

---

### Our 1080P, 50*50 sampled, parallelly generated world (5.184 Billion rays traced)
![Our 1080P, 50*50 sampled, parallelly generated world (5.184 Billion rays traced)](samples/our_1080P_50*50_sampled_parallelly_generated_world_5.184_Billion_rays_traced.png)

---

### Our Scary Alien World (it was a bug)
Came from an error, looked nice, so it stayed.

![Our Scary Alien World (it was a bug)](samples/our_scary_alien_world_(it_was_a_bug).png)

---

### Our Clean Matte World
![Our Clean Matte World](samples/our_clean_matte_world.png)

---

### Our 1080p, 10*10 sampled with 20 ray bound depth world with tiny sibling
![Our 1080p, 10*10 sampled with 20 ray bound depth world with tiny sibling](samples/our_1080p_10*10_sampled_with_20_ray_bound_depth_world_with_tiny_sibling.png)
