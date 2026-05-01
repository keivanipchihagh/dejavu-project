import { useEffect, useRef } from 'react';
import styles from './ParticleNetwork.module.css';

/**
 * Constellation/particle-network background. Dots drift on the canvas;
 * pairs within LINK_DIST draw a faint line between them. The cursor is
 * itself treated as a dot — it links to nearby particles but does NOT
 * attract them (so the field never feels reactive in a gimmicky way).
 *
 * Particles have finite lifetimes and respawn at random edges, fading
 * in and out — the field stays in motion even when nothing is moving.
 *
 * Density is tuned by viewport area so it doesn't get sparse on big
 * monitors or overcrowded on phones.
 */
const LINK_DIST = 150;
const CURSOR_LINK_DIST = 200;
const SPEED = 0.55;
const DOT_RADIUS = 1.9;
const LIFE_MIN = 6_000;   // ms
const LIFE_MAX = 14_000;
const FADE = 900;         // fade-in / fade-out window in ms

export default function ParticleNetwork() {
  const canvasRef = useRef(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    let raf = 0;
    let particles = [];
    let dpr = window.devicePixelRatio || 1;
    const cursor = { x: -9999, y: -9999, active: false };

    const spawn = (w, h) => {
      // Spawn anywhere on the canvas — uniformly distributed. The fade-in
      // (lifeAlpha) makes new dots appear softly, so we don't need them
      // to drift in from edges. Edge-only respawns hollow out the center
      // over time, since particles can leave through the center via wrap
      // but never re-enter there.
      const now = performance.now();
      const life = LIFE_MIN + Math.random() * (LIFE_MAX - LIFE_MIN);
      return {
        x: Math.random() * w,
        y: Math.random() * h,
        vx: (Math.random() - 0.5) * SPEED,
        vy: (Math.random() - 0.5) * SPEED,
        born: now,
        life,
      };
    };

    const resize = () => {
      dpr = window.devicePixelRatio || 1;
      const w = canvas.clientWidth;
      const h = canvas.clientHeight;
      canvas.width = Math.floor(w * dpr);
      canvas.height = Math.floor(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      const target = Math.min(140, Math.max(50, Math.round((w * h) / 14000)));
      // Stagger initial births across one full life cycle so deaths
      // (and the corresponding fade-outs) are spread evenly over time
      // instead of clumping into a single die-off wave.
      particles = Array.from({ length: target }, () => {
        const p = spawn(w, h);
        p.born -= Math.random() * p.life;
        return p;
      });
    };

    // Per-particle alpha based on age — fade-in, steady, fade-out.
    const lifeAlpha = (p, now) => {
      const age = now - p.born;
      if (age < FADE) return age / FADE;
      const remaining = p.life - age;
      if (remaining < FADE) return Math.max(0, remaining / FADE);
      return 1;
    };

    const draw = () => {
      const w = canvas.clientWidth;
      const h = canvas.clientHeight;
      const now = performance.now();
      ctx.clearRect(0, 0, w, h);

      // Update positions; respawn dead particles at the edges.
      for (let i = 0; i < particles.length; i++) {
        const p = particles[i];
        if (now - p.born >= p.life) {
          particles[i] = spawn(w, h);
          continue;
        }
        p.x += p.vx;
        p.y += p.vy;
        // Wrap rather than bounce — combined with edge-respawn, this keeps
        // the field organic instead of pinging off the borders.
        if (p.x < -10) p.x = w + 10;
        else if (p.x > w + 10) p.x = -10;
        if (p.y < -10) p.y = h + 10;
        else if (p.y > h + 10) p.y = -10;
      }

      // Particle-to-particle links — alpha multiplied by both endpoints'
      // life-fade so dying dots gracefully drop their connections.
      ctx.lineWidth = 1;
      for (let i = 0; i < particles.length; i++) {
        const a = particles[i];
        const aA = lifeAlpha(a, now);
        for (let j = i + 1; j < particles.length; j++) {
          const b = particles[j];
          const dx = a.x - b.x;
          const dy = a.y - b.y;
          const d2 = dx * dx + dy * dy;
          if (d2 < LINK_DIST * LINK_DIST) {
            const dist = Math.sqrt(d2);
            const alpha = (1 - dist / LINK_DIST) * 0.4 * aA * lifeAlpha(b, now);
            ctx.strokeStyle = `rgba(93, 169, 255, ${alpha})`;
            ctx.beginPath();
            ctx.moveTo(a.x, a.y);
            ctx.lineTo(b.x, b.y);
            ctx.stroke();
          }
        }
      }

      // Cursor links — brighter than peer links so the pointer reads
      // as a focal point, but the cursor doesn't influence motion.
      if (cursor.active) {
        ctx.lineWidth = 1.1;
        for (const p of particles) {
          const dx = cursor.x - p.x;
          const dy = cursor.y - p.y;
          const d2 = dx * dx + dy * dy;
          if (d2 < CURSOR_LINK_DIST * CURSOR_LINK_DIST) {
            const dist = Math.sqrt(d2);
            const alpha = (1 - dist / CURSOR_LINK_DIST) * 0.7 * lifeAlpha(p, now);
            ctx.strokeStyle = `rgba(130, 188, 255, ${alpha})`;
            ctx.beginPath();
            ctx.moveTo(cursor.x, cursor.y);
            ctx.lineTo(p.x, p.y);
            ctx.stroke();
          }
        }
      }

      // Dots.
      for (const p of particles) {
        const a = lifeAlpha(p, now) * 0.85;
        ctx.fillStyle = `rgba(140, 195, 255, ${a})`;
        ctx.beginPath();
        ctx.arc(p.x, p.y, DOT_RADIUS, 0, Math.PI * 2);
        ctx.fill();
      }

      // Cursor dot — slightly bigger and brighter, with a soft halo.
      if (cursor.active) {
        const grad = ctx.createRadialGradient(cursor.x, cursor.y, 0, cursor.x, cursor.y, 18);
        grad.addColorStop(0, 'rgba(130, 188, 255, 0.55)');
        grad.addColorStop(1, 'rgba(130, 188, 255, 0)');
        ctx.fillStyle = grad;
        ctx.beginPath();
        ctx.arc(cursor.x, cursor.y, 18, 0, Math.PI * 2);
        ctx.fill();

        ctx.fillStyle = 'rgba(180, 215, 255, 1)';
        ctx.beginPath();
        ctx.arc(cursor.x, cursor.y, DOT_RADIUS + 1.2, 0, Math.PI * 2);
        ctx.fill();
      }

      raf = requestAnimationFrame(draw);
    };

    const onMove = (e) => {
      const rect = canvas.getBoundingClientRect();
      cursor.x = e.clientX - rect.left;
      cursor.y = e.clientY - rect.top;
      cursor.active = true;
    };
    const onLeave = () => { cursor.active = false; };

    resize();
    draw();

    window.addEventListener('resize', resize);
    window.addEventListener('mousemove', onMove);
    window.addEventListener('mouseleave', onLeave);
    return () => {
      cancelAnimationFrame(raf);
      window.removeEventListener('resize', resize);
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseleave', onLeave);
    };
  }, []);

  return <canvas ref={canvasRef} className={styles.canvas} aria-hidden="true" />;
}
