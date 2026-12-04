# Canvas

a rewrite of Kogasa's original canvas, used to make quotes.

this project contains a handmade octree-based color quantizer to be used in GIFs.

gif support implements:

- variable palette sizes
- sierra error-diffusion dithering
- respects GIF disposal modes while compositing frames
- upscales GIFs to 300x300+ while maintaining aspect ratio
- reusing scratch buffers to use less memory

## benchmarks

for the gifs:

| style      | gif              | frames | size    | resized | avg        | per-frame | alloc/op |
| ---------- | ---------------- | ------ | ------- | ------- | ---------- | --------- | -------- |
| classic    | final-boss.gif   | 1888   | 160x120 | 400x300 | 11.507919s | 6.095ms   | 528.7 MB |
| minimalist | final-boss.gif   | 1888   | 160x120 | 400x300 | 8.814341s  | 4.669ms   | 791.1 MB |
| classic    | test.gif         | 10     | 320x293 | 328x300 | 132.078ms  | 13.208ms  | 15.2 MB  |
| minimalist | test.gif         | 10     | 320x293 | 328x300 | 62.381ms   | 6.238ms   | 8.4 MB   |
| classic    | umamusume-sd.gif | 14     | 498x498 | 498x498 | 269.858ms  | 19.276ms  | 23.3 MB  |
| minimalist | umamusume-sd.gif | 14     | 498x498 | 498x498 | 200.237ms  | 14.303ms  | 23.7 MB  |

## todo:

- should support downloading tenor/discord.cdn/giphy/klipy gifs.
