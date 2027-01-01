const ramp = ".-~=+*#";
const cellWidth = 8.4;
const cellHeight = 14;
const frameTime = 80;
const levels = 24;
const still = matchMedia("(prefers-reduced-motion: reduce)");
const dark = matchMedia("(prefers-color-scheme: dark)");

class WindField extends HTMLElement {
  constructor() {
    super();
    this.canvas = document.createElement("canvas");
    this.canvas.style.cssText = "display:block;width:100%;height:100%";
    this.attachShadow({ mode: "open" }).append(this.canvas);
  }

  connectedCallback() {
    this.drawn = 0;
    this.restart = () => {
      this.glyphs = null;
      this.paint(performance.now());
    };
    this.observer = new ResizeObserver(this.restart);
    this.observer.observe(this);
    dark.addEventListener("change", this.restart);
    this.tick = (now) => {
      if (!still.matches && now - this.drawn >= frameTime) {
        this.drawn = now;
        this.paint(now);
      }

      this.frame = requestAnimationFrame(this.tick);
    };
    this.frame = requestAnimationFrame(this.tick);
  }

  disconnectedCallback() {
    cancelAnimationFrame(this.frame);
    this.observer.disconnect();
    dark.removeEventListener("change", this.restart);
  }

  prepare() {
    const scale = Math.min(2, devicePixelRatio);
    this.width = Math.round(cellWidth * scale);
    this.height = Math.round(cellHeight * scale);
    this.canvas.width = Math.round(this.clientWidth * scale);
    this.canvas.height = Math.round(this.clientHeight * scale);
    this.glyphs = document.createElement("canvas");
    this.glyphs.width = this.width * levels;
    this.glyphs.height = this.height;

    const pen = this.glyphs.getContext("2d");
    pen.font = `600 ${this.height * 0.98}px ui-monospace, Consolas, Menlo, monospace`;
    pen.textAlign = "center";
    pen.textBaseline = "middle";
    pen.fillStyle = dark.matches ? "#fff" : "#0b0b0b";

    for (let level = 0; level < levels; level++) {
      const strength = (level + 0.5) / levels;
      pen.globalAlpha = 0.07 + strength * 0.5;
      pen.fillText(ramp[Math.min(ramp.length - 1, Math.floor(strength * ramp.length))], (level + 0.5) * this.width, this.height / 2);
    }
  }

  paint(now) {
    if (!this.clientWidth || !this.clientHeight) return;

    if (!this.glyphs) {
      this.prepare();
    }

    const { canvas, glyphs, width, height } = this;
    const pen = canvas.getContext("2d");
    const time = now / 1000 + 4;
    const columns = Math.ceil(canvas.width / width);
    const rows = Math.ceil(canvas.height / height);
    pen.clearRect(0, 0, canvas.width, canvas.height);

    for (let column = 0; column < columns; column++) {
      const across = (column * cellWidth) / 1440;
      const aside = (column * cellWidth - this.clientWidth / 2) / 230;
      const bend = Math.sin(across * 3.1 + time * 0.16) * 1.3;

      for (let row = 0; row < rows; row++) {
        const down = (row * cellHeight) / 900;
        const above = (row * cellHeight - this.clientHeight / 2) / 340;
        const stream = down * 9 + bend + Math.sin(across * 6.3 - time * 0.11 + down * 2) * 0.5;
        const gust = Math.sin(stream * 2.1 + Math.sin(across * 2 + down * 3 - time * 0.2) * 1.2);
        if (gust <= 0) continue;

        const calm = Math.min(1, Math.max(0.1, (aside * aside + above * above - 0.55) * 1.6));
        const strength = gust * calm * (0.55 + 0.45 * Math.sin(across * 5 - time * 0.55 + down * 6));
        if (strength < 0.07) continue;

        const level = Math.min(levels - 1, Math.floor(strength * levels));
        pen.drawImage(glyphs, level * width, 0, width, height, column * width, row * height, width, height);
      }
    }
  }
}

customElements.define("wind-field", WindField);
