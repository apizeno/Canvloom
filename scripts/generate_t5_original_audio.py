#!/usr/bin/env python3
"""
Canvloom T5 Original Procedural Audio & Sound Design Generator (Zero Paid Calls).

Synthesizes 100% original, MIT-licensed, reproducible stereo music and Foley/SFX
for both T5 featured templates:
  1. tpl-seaside-birthday-postcard (20.0s, 96 BPM, warm felt-piano + guitar + seaside SFX)
  2. tpl-newyear-code-rain-fireworks (20.0s, 120 BPM, progressive electronic + cyber/fireworks SFX)

Uses only Python stdlib (math, random, struct, wave, hashlib, json) + local FFmpeg
to encode normalized 44.1 kHz stereo MP3 files and emit an authoritative
license + SHA-256 manifest at `frontend/public/motion/audio/t5/manifest.json`.
"""

from __future__ import annotations

import hashlib
import json
import math
import os
import random
import struct
import subprocess
import tempfile
import wave
from pathlib import Path

SR = 44100
REPO_ROOT = Path(__file__).resolve().parent.parent
OUT_DIR = REPO_ROOT / "frontend" / "public" / "motion" / "audio" / "t5"


def midi_to_hz(note: float) -> float:
    return 440.0 * (2.0 ** ((note - 69.0) / 12.0))


def make_buffer(duration_sec: float) -> tuple[list[float], list[float]]:
    n = int(round(duration_sec * SR))
    return [0.0] * n, [0.0] * n


def add_stereo_reverb(left: list[float], right: list[float], wet: float = 0.24) -> None:
    """Lightweight deterministic multi-tap Schroeder comb/allpass stereo reverb."""
    delays_l = [1557, 2111, 2903, 3727]
    delays_r = [1613, 2179, 2963, 3803]
    gains = [0.42, 0.34, 0.26, 0.19]
    n = len(left)
    out_l = [0.0] * n
    out_r = [0.0] * n
    for d, g in zip(delays_l, gains):
        for i in range(d, n):
            out_l[i] += left[i - d] * g
    for d, g in zip(delays_r, gains):
        for i in range(d, n):
            out_r[i] += right[i - d] * g
    for i in range(n):
        left[i] = left[i] * (1.0 - wet * 0.5) + out_l[i] * wet
        right[i] = right[i] * (1.0 - wet * 0.5) + out_r[i] * wet


def add_felt_piano_note(
    left: list[float],
    right: list[float],
    start_sec: float,
    dur_sec: float,
    midi_note: float,
    amp: float = 0.18,
    pan: float = 0.0,
) -> None:
    """Warm felt-piano voice with soft hammer attack and decaying harmonics."""
    hz = midi_to_hz(midi_note)
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_note = int(dur_sec * SR)
    l_gain = amp * math.sqrt(0.5 * (1.0 - pan))
    r_gain = amp * math.sqrt(0.5 * (1.0 + pan))
    two_pi = 2.0 * math.pi
    for i in range(n_note):
        idx = s0 + i
        if idx < 0 or idx >= n_tot:
            continue
        t = i / SR
        att = min(1.0, t / 0.018)
        dec = math.exp(-t * (1.35 + (midi_note - 48) * 0.025))
        rel = 1.0 if t < dur_sec - 0.12 else max(0.0, (dur_sec - t) / 0.12)
        env = att * dec * rel
        sig = (
            1.00 * math.sin(two_pi * hz * t)
            + 0.34 * math.sin(two_pi * hz * 2.0 * t) * math.exp(-t * 2.2)
            + 0.14 * math.sin(two_pi * hz * 3.0 * t) * math.exp(-t * 4.0)
            + 0.05 * math.sin(two_pi * hz * 4.0 * t) * math.exp(-t * 6.5)
        )
        val = sig * env
        left[idx] += val * l_gain
        right[idx] += val * r_gain


def add_nylon_pluck(
    left: list[float],
    right: list[float],
    start_sec: float,
    dur_sec: float,
    midi_note: float,
    amp: float = 0.13,
    pan: float = 0.0,
    rng: random.Random | None = None,
) -> None:
    """Karplus-Strong plucked acoustic guitar string."""
    hz = midi_to_hz(midi_note)
    period = max(8, int(round(SR / hz)))
    r = rng or random.Random(int(midi_note * 1000 + start_sec * 100))
    ring = [r.uniform(-1.0, 1.0) for _ in range(period)]
    # Smooth initial excitation for warm nylon tone
    for _ in range(2):
        ring = [0.5 * (ring[k] + ring[(k - 1) % period]) for k in range(period)]
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_note = int(dur_sec * SR)
    l_gain = amp * math.sqrt(0.5 * (1.0 - pan))
    r_gain = amp * math.sqrt(0.5 * (1.0 + pan))
    pos = 0
    for i in range(n_note):
        idx = s0 + i
        if idx >= n_tot:
            break
        nxt = (pos + 1) % period
        val = 0.4975 * (ring[pos] + ring[nxt])
        ring[pos] = val
        pos = nxt
        if idx >= 0:
            t = i / SR
            rel = 1.0 if t < dur_sec - 0.08 else max(0.0, (dur_sec - t) / 0.08)
            left[idx] += val * rel * l_gain
            right[idx] += val * rel * r_gain


def add_bell_chime(
    left: list[float],
    right: list[float],
    start_sec: float,
    dur_sec: float,
    midi_note: float,
    amp: float = 0.11,
    pan: float = 0.0,
) -> None:
    """Delicate music-box / celesta bell harmonic voice."""
    hz = midi_to_hz(midi_note)
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_note = int(dur_sec * SR)
    l_gain = amp * math.sqrt(0.5 * (1.0 - pan))
    r_gain = amp * math.sqrt(0.5 * (1.0 + pan))
    two_pi = 2.0 * math.pi
    for i in range(n_note):
        idx = s0 + i
        if idx < 0 or idx >= n_tot:
            continue
        t = i / SR
        env = min(1.0, t / 0.005) * math.exp(-t * 3.1)
        sig = (
            math.sin(two_pi * hz * t)
            + 0.28 * math.sin(two_pi * hz * 2.756 * t) * math.exp(-t * 5.0)
            + 0.12 * math.sin(two_pi * hz * 5.404 * t) * math.exp(-t * 8.0)
        )
        left[idx] += sig * env * l_gain
        right[idx] += sig * env * r_gain


def add_supersaw_pad(
    left: list[float],
    right: list[float],
    start_sec: float,
    dur_sec: float,
    midi_notes: list[float],
    amp: float = 0.075,
    cutoff_sweep: bool = False,
) -> None:
    """Rich detuned warm electronic chord pad for New Year track."""
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_note = int(dur_sec * SR)
    two_pi = 2.0 * math.pi
    freqs = [midi_to_hz(m) for m in midi_notes]
    for i in range(n_note):
        idx = s0 + i
        if idx < 0 or idx >= n_tot:
            continue
        t = i / SR
        att = min(1.0, t / 0.12)
        rel = 1.0 if t < dur_sec - 0.18 else max(0.0, (dur_sec - t) / 0.18)
        env = att * rel
        bright = 0.55 + 0.45 * (t / max(0.01, dur_sec)) if cutoff_sweep else 0.72
        sl = 0.0
        sr_v = 0.0
        for f in freqs:
            # 3-harmonic warm saw approximation with slight stereo detune
            fl = f * 0.996
            fr = f * 1.004
            sl += (
                math.sin(two_pi * fl * t)
                + 0.45 * bright * math.sin(two_pi * fl * 2 * t)
                + 0.22 * bright * math.sin(two_pi * fl * 3 * t)
            )
            sr_v += (
                math.sin(two_pi * fr * t)
                + 0.45 * bright * math.sin(two_pi * fr * 2 * t)
                + 0.22 * bright * math.sin(two_pi * fr * 3 * t)
            )
        scale = (amp / max(1, len(freqs))) * env
        left[idx] += sl * scale
        right[idx] += sr_v * scale


def add_kick(left: list[float], right: list[float], start_sec: float, amp: float = 0.34) -> None:
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_k = int(0.24 * SR)
    phase = 0.0
    for i in range(n_k):
        idx = s0 + i
        if idx < 0 or idx >= n_tot:
            continue
        t = i / SR
        freq = 46.0 + 115.0 * math.exp(-t * 32.0)
        phase += 2.0 * math.pi * freq / SR
        env = math.exp(-t * 11.5)
        v = math.sin(phase) * env * amp
        left[idx] += v
        right[idx] += v


def add_hat(
    left: list[float],
    right: list[float],
    start_sec: float,
    amp: float = 0.07,
    dur: float = 0.055,
    pan: float = 0.15,
    rng: random.Random | None = None,
) -> None:
    r = rng or random.Random(int(start_sec * 10000))
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_h = int(dur * SR)
    prev = 0.0
    lg = amp * math.sqrt(0.5 * (1.0 - pan))
    rg = amp * math.sqrt(0.5 * (1.0 + pan))
    for i in range(n_h):
        idx = s0 + i
        if idx < 0 or idx >= n_tot:
            continue
        t = i / SR
        wn = r.uniform(-1.0, 1.0)
        hp = wn - 0.85 * prev
        prev = wn
        env = math.exp(-t * (42.0 if dur < 0.08 else 16.0))
        left[idx] += hp * env * lg
        right[idx] += hp * env * rg


def add_synth_arp(
    left: list[float],
    right: list[float],
    start_sec: float,
    dur_sec: float,
    midi_note: float,
    amp: float = 0.11,
    pan: float = 0.0,
) -> None:
    hz = midi_to_hz(midi_note)
    s0 = int(start_sec * SR)
    n_tot = len(left)
    n_n = int(dur_sec * SR)
    lg = amp * math.sqrt(0.5 * (1.0 - pan))
    rg = amp * math.sqrt(0.5 * (1.0 + pan))
    two_pi = 2.0 * math.pi
    for i in range(n_n):
        idx = s0 + i
        if idx < 0 or idx >= n_tot:
            continue
        t = i / SR
        env = min(1.0, t / 0.006) * math.exp(-t * 7.0)
        sig = math.sin(two_pi * hz * t) + 0.35 * math.sin(two_pi * hz * 2 * t) + 0.15 * math.sin(two_pi * hz * 3 * t)
        left[idx] += sig * env * lg
        right[idx] += sig * env * rg


def soft_limit_and_normalize(left: list[float], right: list[float], peak_target: float = 0.88) -> None:
    peak = max(1e-6, max(max(abs(x) for x in left), max(abs(x) for x in right)))
    gain = peak_target / peak
    for i in range(len(left)):
        left[i] = math.tanh(left[i] * gain * 1.05) * 0.94
        right[i] = math.tanh(right[i] * gain * 1.05) * 0.94


def write_mp3(left: list[float], right: list[float], out_path: Path) -> tuple[str, int]:
    soft_limit_and_normalize(left, right)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(suffix=".wav", delete=False) as tf:
        wav_path = Path(tf.name)
    try:
        with wave.open(str(wav_path), "wb") as wf:
            wf.setnchannels(2)
            wf.setsampwidth(2)
            wf.setframerate(SR)
            frames = bytearray()
            for l_v, r_v in zip(left, right):
                li = max(-32767, min(32767, int(l_v * 32767.0)))
                ri = max(-32767, min(32767, int(r_v * 32767.0)))
                frames += struct.pack("<hh", li, ri)
            wf.writeframes(bytes(frames))
        subprocess.run(
            [
                "ffmpeg",
                "-y",
                "-loglevel",
                "error",
                "-i",
                str(wav_path),
                "-c:a",
                "libmp3lame",
                "-b:a",
                "160k",
                "-ar",
                "44100",
                "-ac",
                "2",
                str(out_path),
            ],
            check=True,
        )
    finally:
        if wav_path.exists():
            wav_path.unlink()
    data = out_path.read_bytes()
    return hashlib.sha256(data).hexdigest(), len(data)


# ==============================================================================
# 1. SEASIDE BIRTHDAY POSTCARD (20.0s, 96 BPM, Key of F Major)
# ==============================================================================

def build_birthday_bgm() -> tuple[list[float], list[float]]:
    dur = 20.0
    beat = 60.0 / 96.0  # 0.625s per beat, 32 beats = 20.0s
    l, r = make_buffer(dur)
    rng = random.Random(20270618)

    # 8-bar progression (4 beats per bar = 2.5s per bar = 20.0s total)
    # Act 1 (0-5s): Fmaj7 -> C/E (warm seaside breeze intro)
    # Act 2 (5-10s): Dm7 -> Bbmaj7 (photos flying into heart)
    # Act 3 (10-15s): Fmaj7 -> Gm7 (strawberry cake & candle wish)
    # Act 4 (15-20s): C9sus4 -> Fmaj9 (handwritten blessing & tender seaside outro)
    bars = [
        (53, [65, 69, 72, 76]),  # Fmaj7
        (52, [64, 67, 72, 76]),  # C/E
        (50, [62, 65, 69, 72]),  # Dm7
        (46, [62, 65, 69, 70]),  # Bbmaj7
        (53, [65, 69, 72, 76]),  # Fmaj7
        (55, [62, 67, 70, 74]),  # Gm7
        (48, [62, 65, 67, 70]),  # C9sus4
        (53, [65, 69, 72, 76]),  # Fmaj9
    ]

    melody = [
        # Bar 1-2 (0.0-5.0s)
        (0.5, 76, 1.2, 0.14), (2.0, 77, 0.8, 0.13), (3.0, 79, 1.2, 0.15),
        (4.5, 76, 1.2, 0.14), (6.0, 72, 1.4, 0.14),
        # Bar 3-4 (5.0-10.0s) - brighter photo collage bloom
        (8.0, 74, 0.9, 0.16), (9.0, 76, 0.9, 0.16), (10.0, 77, 1.2, 0.18), (11.5, 76, 0.6, 0.15),
        (12.0, 74, 1.4, 0.17), (14.0, 72, 0.9, 0.15), (15.0, 74, 0.9, 0.16),
        # Bar 5-6 (10.0-15.0s) - warm birthday cake climax
        (16.0, 77, 1.3, 0.19), (17.5, 79, 0.8, 0.18), (18.5, 81, 1.4, 0.20),
        (20.0, 79, 1.0, 0.18), (21.0, 77, 1.0, 0.17), (22.0, 74, 1.5, 0.17),
        # Bar 7-8 (15.0-20.0s) - tender resolving coda
        (24.0, 76, 1.2, 0.17), (25.5, 74, 1.0, 0.16), (26.5, 72, 1.4, 0.15),
        (28.0, 77, 2.8, 0.17), (29.5, 81, 2.4, 0.12),
    ]

    for b_idx, (bass, chord) in enumerate(bars):
        t0 = b_idx * 4 * beat
        # Warm felt piano bass + chord
        add_felt_piano_note(l, r, t0, 2.45, bass, amp=0.16, pan=-0.22)
        for ci, cn in enumerate(chord):
            add_felt_piano_note(l, r, t0 + ci * 0.04, 2.3, cn, amp=0.095, pan=-0.1 + ci * 0.12)
        # Nylon acoustic guitar gentle eighth-note arpeggio
        pattern = [0, 1, 2, 3, 2, 1, 3, 2]
        for step, pi in enumerate(pattern):
            st = t0 + step * 0.5 * beat
            if st < 19.2:
                add_nylon_pluck(l, r, st, 1.25, chord[pi] - 12 if step == 0 else chord[pi], amp=0.095, pan=0.25 - (step % 2) * 0.35, rng=rng)
        # Music-box sparkle in Act 3 (cake climax, bars 4-5)
        if b_idx in (4, 5):
            for step in range(4):
                add_bell_chime(l, r, t0 + step * beat, 1.4, chord[step % len(chord)] + 12, amp=0.065, pan=-0.3 + step * 0.2)

    for b_pos, note, b_dur, amp in melody:
        add_felt_piano_note(l, r, b_pos * beat, b_dur * beat, note, amp=amp, pan=0.08)
        if b_pos >= 16.0:
            add_bell_chime(l, r, b_pos * beat, b_dur * beat * 1.1, note + 12, amp=amp * 0.32, pan=-0.15)

    add_stereo_reverb(l, r, wet=0.28)
    # Gentle fade-in and warm natural tail fade-out
    for i in range(len(l)):
        t = i / SR
        fade = min(1.0, t / 0.8) * (1.0 if t < 18.4 else max(0.0, (20.0 - t) / 1.6))
        l[i] *= fade
        r[i] *= fade
    return l, r


def build_birthday_sfx_waves() -> tuple[list[float], list[float]]:
    dur = 20.0
    l, r = make_buffer(dur)
    rng = random.Random(7001)
    # Pink-ish low-pass filtered surf with slow natural wave swells
    lp_l = lp_r = 0.0
    for i in range(len(l)):
        t = i / SR
        swell = 0.38 + 0.35 * math.sin(2.0 * math.pi * 0.16 * t - 0.8) + 0.22 * math.sin(2.0 * math.pi * 0.07 * t)
        swell = max(0.12, swell)
        nl = rng.uniform(-1.0, 1.0)
        nr = rng.uniform(-1.0, 1.0)
        alpha = 0.025 + 0.055 * swell
        lp_l += alpha * (nl - lp_l)
        lp_r += alpha * (nr - lp_r)
        env = min(1.0, t / 1.2) * (1.0 if t < 18.2 else max(0.0, (20.0 - t) / 1.8))
        l[i] = lp_l * swell * env * 0.45
        r[i] = lp_r * swell * env * 0.45
    return l, r


def build_birthday_sfx_heart() -> tuple[list[float], list[float]]:
    l, r = make_buffer(0.9)
    add_bell_chime(l, r, 0.0, 0.65, 81, amp=0.22, pan=-0.15)
    add_bell_chime(l, r, 0.09, 0.75, 88, amp=0.26, pan=0.18)
    add_stereo_reverb(l, r, wet=0.22)
    return l, r


def build_birthday_sfx_photo_drop() -> tuple[list[float], list[float]]:
    l, r = make_buffer(0.6)
    rng = random.Random(7002)
    lp = 0.0
    for i in range(len(l)):
        t = i / SR
        wn = rng.uniform(-1.0, 1.0)
        lp += 0.18 * (wn - lp)
        whoosh = math.exp(-((t - 0.08) ** 2) / 0.004) * (wn - lp * 0.5) * 0.38
        snap = math.sin(2.0 * math.pi * 240.0 * t) * math.exp(-t * 48.0) * 0.45 if t >= 0.10 else 0.0
        l[i] = whoosh + snap
        r[i] = whoosh * 0.9 + snap
    return l, r


def build_birthday_sfx_paper_flip() -> tuple[list[float], list[float]]:
    l, r = make_buffer(0.85)
    rng = random.Random(7003)
    lp = 0.0
    for i in range(len(l)):
        t = i / SR
        wn = rng.uniform(-1.0, 1.0)
        lp += 0.12 * (wn - lp)
        hp = wn - lp
        env = math.exp(-((t - 0.22) ** 2) / 0.022) + 0.55 * math.exp(-((t - 0.48) ** 2) / 0.015)
        l[i] = hp * env * 0.35
        r[i] = (hp * 0.8 + lp * 0.3) * env * 0.35
    return l, r


def build_birthday_sfx_candle_blow() -> tuple[list[float], list[float]]:
    l, r = make_buffer(1.4)
    rng = random.Random(7004)
    lp = 0.0
    for i in range(len(l)):
        t = i / SR
        wn = rng.uniform(-1.0, 1.0)
        lp += (0.04 + 0.08 * math.exp(-t * 1.5)) * (wn - lp)
        breeze = math.exp(-((t - 0.42) ** 2) / 0.09) * lp * 0.72
        sizzle = math.exp(-((t - 0.78) ** 2) / 0.018) * (wn - lp) * 0.14
        l[i] = breeze + sizzle
        r[i] = breeze * 0.92 + sizzle * 1.1
    return l, r


def build_birthday_sfx_smoke_sparkle() -> tuple[list[float], list[float]]:
    l, r = make_buffer(2.0)
    notes = [84, 88, 91, 93, 96, 100]
    for idx, n in enumerate(notes):
        add_bell_chime(l, r, idx * 0.22, 0.95, n, amp=0.14, pan=-0.45 + idx * 0.18)
    add_stereo_reverb(l, r, wet=0.35)
    return l, r


# ==============================================================================
# 2. NEW YEAR CODE RAIN & FIREWORKS (20.0s, 120 BPM, Key of D Minor -> F/D Lift)
# ==============================================================================

def build_newyear_bgm() -> tuple[list[float], list[float]]:
    dur = 20.0
    beat = 60.0 / 120.0  # 0.5s per beat, 40 beats = 20.0s
    l, r = make_buffer(dur)
    rng = random.Random(20270101)

    # Act 1 (0.0-6.5s, beats 0-13): Digital Memory Space — atmospheric cyber pulse
    # Act 2 (6.5-12.5s, beats 13-25): Commands + 3-2-1 Countdown buildup
    # Act 3 (12.5-20.0s, beats 25-40): Code Launch, Fireworks Climax & 2027 Reveal
    chords_by_bar = [
        (0.0, 2.0, [50, 57, 62, 65], False),    # Dm
        (2.0, 2.0, [46, 53, 58, 62], False),    # Bb
        (4.0, 2.0, [48, 55, 60, 64], False),    # C
        (6.0, 2.0, [50, 57, 62, 65], True),     # Dm build
        (8.0, 2.0, [46, 53, 58, 62], True),     # Bb build
        (10.0, 2.5, [48, 55, 60, 64, 67], True),# Csus buildup into countdown
        (12.5, 2.0, [53, 60, 65, 69, 72], False),# Fmaj7 fireworks burst!
        (14.5, 2.0, [48, 55, 60, 64, 67], False),# C major soaring
        (16.5, 1.5, [50, 57, 62, 66, 69], False),# D major triumphant lift!
        (18.0, 2.0, [50, 57, 62, 66, 74], False),# D major warm resolution
    ]
    for st, d, notes, sweep in chords_by_bar:
        add_supersaw_pad(l, r, st, d + 0.15, notes, amp=0.14 if st >= 12.5 else 0.085, cutoff_sweep=sweep)

    # Kick & Hi-hat electronic rhythm
    for b in range(40):
        t = b * beat
        if b < 24:
            add_kick(l, r, t, amp=0.28 if b < 16 else 0.34)
            add_hat(l, r, t + 0.25, amp=0.06, pan=0.2, rng=rng)
            if b >= 18:  # Snare/hat buildup during countdown
                add_hat(l, r, t + 0.125, amp=0.05, pan=-0.2, rng=rng)
                add_hat(l, r, t + 0.375, amp=0.05, pan=0.2, rng=rng)
        elif b == 24:
            # Breath before drop (12.0-12.5s)
            pass
        elif b < 37:
            add_kick(l, r, t, amp=0.38)
            add_hat(l, r, t + 0.25, amp=0.085, dur=0.09, pan=0.25, rng=rng)

    # 16th-note cyber arpeggio
    arp_scale_minor = [62, 65, 69, 72, 74, 72, 69, 65]
    arp_scale_major = [65, 69, 72, 77, 81, 77, 72, 69]
    for step in range(int(19.0 / 0.125)):
        t = step * 0.125
        if 12.0 <= t < 12.5:
            continue
        scale = arp_scale_major if t >= 12.5 else arp_scale_minor
        note = scale[step % len(scale)]
        if t >= 16.5:
            note += 2  # D major triumphant lift
        pan = math.sin(step * 0.6) * 0.45
        add_synth_arp(l, r, t, 0.18, note, amp=0.10 if t >= 12.5 else 0.065, pan=pan)

    # Triumphant fireworks lead bells (12.5-19.5s)
    lead = [
        (12.5, 81, 0.8), (13.25, 84, 0.7), (14.0, 86, 1.0),
        (15.0, 84, 0.6), (15.5, 81, 0.9), (16.5, 86, 1.5), (18.0, 86, 1.8),
    ]
    for st, n, d in lead:
        add_bell_chime(l, r, st, d, n, amp=0.14, pan=0.0)

    add_stereo_reverb(l, r, wet=0.25)
    for i in range(len(l)):
        t = i / SR
        fade = min(1.0, t / 0.4) * (1.0 if t < 18.6 else max(0.0, (20.0 - t) / 1.4))
        l[i] *= fade
        r[i] *= fade
    return l, r


def build_ny_sfx_code_flow() -> tuple[list[float], list[float]]:
    l, r = make_buffer(2.2)
    notes = [74, 77, 81, 86, 89, 86, 81, 77, 86, 93]
    for idx, n in enumerate(notes):
        add_synth_arp(l, r, idx * 0.18, 0.24, n, amp=0.13, pan=-0.5 + (idx % 5) * 0.25)
    add_stereo_reverb(l, r, wet=0.30)
    return l, r


def build_ny_sfx_dotmatrix_tick() -> tuple[list[float], list[float]]:
    l, r = make_buffer(0.45)
    add_synth_arp(l, r, 0.0, 0.15, 86, amp=0.18, pan=-0.2)
    add_synth_arp(l, r, 0.07, 0.22, 93, amp=0.16, pan=0.2)
    return l, r


def build_ny_sfx_cmd_exec() -> tuple[list[float], list[float]]:
    l, r = make_buffer(0.65)
    add_synth_arp(l, r, 0.0, 0.2, 74, amp=0.18, pan=-0.15)
    add_synth_arp(l, r, 0.08, 0.25, 81, amp=0.20, pan=0.0)
    add_bell_chime(l, r, 0.16, 0.45, 86, amp=0.18, pan=0.15)
    return l, r


def build_ny_sfx_countdown_hit() -> tuple[list[float], list[float]]:
    l, r = make_buffer(0.75)
    add_kick(l, r, 0.0, amp=0.45)
    add_bell_chime(l, r, 0.0, 0.65, 74, amp=0.22, pan=0.0)
    add_stereo_reverb(l, r, wet=0.25)
    return l, r


def build_ny_sfx_launch_rise() -> tuple[list[float], list[float]]:
    l, r = make_buffer(1.1)
    rng = random.Random(8001)
    phase = 0.0
    lp = 0.0
    for i in range(len(l)):
        t = i / SR
        freq = 320.0 + 1850.0 * (t ** 1.6)
        phase += 2.0 * math.pi * freq / SR
        wn = rng.uniform(-1.0, 1.0)
        lp += 0.2 * (wn - lp)
        env = min(1.0, t / 0.15) * (1.0 if t < 0.92 else max(0.0, (1.1 - t) / 0.18))
        val = (math.sin(phase) * 0.22 + (wn - lp) * 0.26) * env
        l[i] = val * (0.9 + 0.1 * math.sin(t * 14))
        r[i] = val * (0.9 - 0.1 * math.sin(t * 14))
    return l, r


def build_ny_sfx_firework_burst() -> tuple[list[float], list[float]]:
    l, r = make_buffer(1.8)
    rng = random.Random(8002)
    add_kick(l, r, 0.0, amp=0.52)
    lp_l = lp_r = 0.0
    for i in range(len(l)):
        t = i / SR
        wn_l = rng.uniform(-1.0, 1.0)
        wn_r = rng.uniform(-1.0, 1.0)
        lp_l += 0.14 * (wn_l - lp_l)
        lp_r += 0.14 * (wn_r - lp_r)
        boom = math.exp(-t * 3.8) * 0.55
        crackle = (1.0 if rng.random() > 0.985 else 0.12) * math.exp(-max(0.0, t - 0.12) * 2.4) * 0.35
        l[i] += lp_l * boom + (wn_l - lp_l) * crackle
        r[i] += lp_r * boom + (wn_r - lp_r) * crackle
    add_stereo_reverb(l, r, wet=0.35)
    return l, r


def build_ny_sfx_greeting_bloom() -> tuple[list[float], list[float]]:
    l, r = make_buffer(2.2)
    add_supersaw_pad(l, r, 0.0, 2.0, [62, 66, 69, 74], amp=0.16)
    for idx, n in enumerate([74, 78, 81, 86, 90]):
        add_bell_chime(l, r, idx * 0.14, 1.5, n, amp=0.16, pan=-0.4 + idx * 0.2)
    add_stereo_reverb(l, r, wet=0.34)
    return l, r


def main() -> None:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    specs = [
        ("t5_birthday_seaside_bgm.mp3", "bgm", "tpl-seaside-birthday-postcard", "Warm felt-piano, nylon guitar & music-box original score (96 BPM, F major, 20.0s)", build_birthday_bgm),
        ("t5_bday_sfx_waves.mp3", "sfx", "tpl-seaside-birthday-postcard", "Stereo ocean surf and sea breeze bed (20.0s)", build_birthday_sfx_waves),
        ("t5_bday_sfx_heart_like.mp3", "sfx", "tpl-seaside-birthday-postcard", "Sparkling dual-chime heart like feedback", build_birthday_sfx_heart),
        ("t5_bday_sfx_photo_drop.mp3", "sfx", "tpl-seaside-birthday-postcard", "Polaroid photo card snap & soft air whoosh", build_birthday_sfx_photo_drop),
        ("t5_bday_sfx_paper_flip.mp3", "sfx", "tpl-seaside-birthday-postcard", "Postcard paper fold & page turn", build_birthday_sfx_paper_flip),
        ("t5_bday_sfx_candle_blow.mp3", "sfx", "tpl-seaside-birthday-postcard", "Sea breeze candle blowout & soft ember fade", build_birthday_sfx_candle_blow),
        ("t5_bday_sfx_smoke_sparkle.mp3", "sfx", "tpl-seaside-birthday-postcard", "Celesta shimmer for smoke Happy Birthday writing", build_birthday_sfx_smoke_sparkle),
        ("t5_newyear_electronic_bgm.mp3", "bgm", "tpl-newyear-code-rain-fireworks", "Progressive melodic electronic New Year score (120 BPM, Dm->F->D lift, 20.0s)", build_newyear_bgm),
        ("t5_ny_sfx_code_flow.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "Crystalline digital code rain flow", build_ny_sfx_code_flow),
        ("t5_ny_sfx_dotmatrix_tick.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "LED dot-matrix keyword switch & pearl sweep", build_ny_sfx_dotmatrix_tick),
        ("t5_ny_sfx_cmd_exec.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "Sci-fi New Year command execution confirm", build_ny_sfx_cmd_exec),
        ("t5_ny_sfx_countdown_hit.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "Cinematic countdown sub-boom & resonant chime", build_ny_sfx_countdown_hit),
        ("t5_ny_sfx_launch_rise.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "Ascending code-to-firework launch whistle", build_ny_sfx_launch_rise),
        ("t5_ny_sfx_firework_burst.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "Layered firework burst, crackle & distant echo", build_ny_sfx_firework_burst),
        ("t5_ny_sfx_greeting_bloom.mp3", "sfx", "tpl-newyear-code-rain-fireworks", "Triumphant New Year greeting chord & bell bloom", build_ny_sfx_greeting_bloom),
    ]

    entries = []
    for fname, kind, tpl_id, desc, fn in specs:
        l, r = fn()
        fp = OUT_DIR / fname
        sha, size = write_mp3(l, r, fp)
        entries.append(
            {
                "fileName": fname,
                "publicUrl": f"/motion/audio/t5/{fname}",
                "kind": kind,
                "templateId": tpl_id,
                "description": desc,
                "author": "Canvloom Project (Procedural Synthesis via scripts/generate_t5_original_audio.py)",
                "license": "MIT",
                "commercialUseAllowed": True,
                "redistributionAllowed": True,
                "mimeType": "audio/mpeg",
                "durationSec": round(len(l) / SR, 3),
                "sampleRateHz": SR,
                "channels": 2,
                "sizeBytes": size,
                "sha256": sha,
            }
        )
        print(f"OK {fname}: {round(len(l)/SR,2)}s, {size} bytes, sha256={sha[:16]}...", flush=True)

    manifest = {
        "schemaVersion": "1.0",
        "license": "MIT",
        "origin": "100% original procedural synthesis (zero external downloads, zero paid APIs)",
        "generator": "scripts/generate_t5_original_audio.py",
        "tracks": entries,
    }
    manifest_path = OUT_DIR / "manifest.json"
    manifest_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Wrote {manifest_path} ({len(entries)} tracks)")


if __name__ == "__main__":
    main()
