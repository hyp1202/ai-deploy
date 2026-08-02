from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "assets" / "doctor-deploy-demo.gif"
WIDTH, HEIGHT = 1200, 675

try:
    regular = ImageFont.truetype("/Library/Fonts/Arial Unicode.ttf", 22)
    title_font = ImageFont.truetype("/Library/Fonts/Arial Unicode.ttf", 28)
except OSError:
    regular = ImageFont.load_default()
    title_font = regular

frames = [
    ("01 · 本地只读体检", [
        ("$ ai-deploy doctor --project examples/vue-springboot-mysql --local", "accent"),
        ("不会构建、拉取镜像或执行项目脚本", "muted"),
        ("跳过 .env、私钥、凭据目录与符号链接", "muted"),
    ]),
    ("02 · 结构化报告", [
        ("Doctor 完成：A 级（COMPATIBLE）", "ok"),
        ("技术栈：Go · PostgreSQL · Docker Compose", "normal"),
        ("JSON + Markdown · 文件权限 0600", "normal"),
        ("✓ golden report matched", "ok"),
    ]),
    ("03 · Demo 真实启动", [
        ("$ docker compose up -d --build --wait", "accent"),
        ("✓ app health: HTTP 200", "ok"),
        ("✓ PostgreSQL init: demo_item = 1", "ok"),
        ("✓ container cleanup and volume removal", "ok"),
    ]),
    ("04 · V1 发布证据", [
        ("3 demos · 4 release targets · SHA-256", "normal"),
        ("A/B/C/D golden · read-only · secret canary = 0", "normal"),
        ("github.com/hyp1202/ai-deploy", "accent"),
    ]),
]

palette = {"normal": "#e8fbff", "muted": "#8fb8c5", "accent": "#6ee7f2", "ok": "#39d98a"}
images = []
for index, (heading, lines) in enumerate(frames, 1):
    image = Image.new("RGB", (WIDTH, HEIGHT), "#071b2a")
    draw = ImageDraw.Draw(image)
    draw.rounded_rectangle((38, 38, 1162, 637), radius=20, fill="#06151f", outline="#2a5968", width=2)
    for x, color in ((72, "#ff6b6b"), (98, "#ffd166"), (124, "#39d98a")):
        draw.ellipse((x - 8, 64, x + 8, 80), fill=color)
    draw.text((165, 58), "AI-Deploy Doctor · verified demo", font=regular, fill="#8fb8c5")
    draw.text((72, 128), heading, font=title_font, fill="#e8fbff")
    y = 220
    for line, tone in lines:
        draw.text((72, y), line, font=regular, fill=palette[tone])
        y += 62
    draw.text((72, 582), f"frame {index}/4 · Doctor v1.0.0", font=regular, fill="#527888")
    images.append(image)

OUTPUT.parent.mkdir(parents=True, exist_ok=True)
images[0].save(OUTPUT, save_all=True, append_images=images[1:], duration=[1600, 1800, 1800, 2200], loop=0, optimize=True)
print(OUTPUT)
