#!/usr/bin/env python3
"""Canvloom Original MIT Studio Audio Composer for User HTML Templates.

Generates 100% original, MIT-licensed, commercially usable, openly redistributable
48 kHz 16-bit stereo WAV BGM (2 A/B candidates per template) and event-synced SFX
for:
  1. `tpl-star-rain-newyear`  (16.05s)
  2. `tpl-christmas-code-letter` (22.00s)

Uses multi-harmonic acoustic piano physical modeling, warm stereo string pad
ensembles, metallic celesta/bell overtones, organic water-ripple foley, Schroeder
stereo hall reverb, soft-clipping true-peak protection, and FFmpeg loudness
measurement. Deterministic PRNG (zero unseeded randomness).
"""

from __future__ import annotations

import hashlib
import json
import math
import random
import re
import struct
import subprocess
import wave
from datetime import datetime, timezone
from pathlib import Path

SR = 48000
REPO_ROOT = Path(__file__).resolve().parent.parent
AUDIO_ROOT = REPO_ROOT / "frontend" / "public" / "motion" / "audio" / "user_templates"


def midi_to_hz(note: float) -> float:
    return 440.0 * (2.0 ** ((note - 69.0) / 12.0))


def new_stereo(dur_sec: float) -> tuple[list[float], list[float]]:
    n = int(round(dur_sec * SR))
    return [0.0] * n, [0.0] * n


def add_piano_note(L: list[float], R: list[float], t0: float, midi: float, dur: float, vel: float = 0.28, pan: float = 0.0) -> None:
    """Rich multi-harmonic acoustic piano note with hammer attack & warm decay."""
    f0 = midi_to_hz(midi)
    i0 = max(0, int(round(t0 * SR)))
    i1 = min(len(L), int(round((t0 + dur) * SR)))
    if i1 <= i0:
        return
    lg = vel * math.cos((pan + 1.0) * math.pi * 0.25)
    rg = vel * math.sin((pan + 1.0) * math.pi * 0.25)
    # Piano harmonic weights & decay rates (higher partials decay faster)
    harmonics = [
        (1.0, 1.00, 1.45),
        (2.0005, 0.48, 2.2),
        (3.0012, 0.22, 3.3),
        (4.0025, 0.11, 4.8),
        (5.0040, 0.055, 6.6),
        (6.0065, 0.025, 8.5),
    ]
    two_pi = 2.0 * math.pi
    rel_len = min(0.35, dur * 0.25)
    for i in range(i0, i1):
        dt = (i - i0) / SR
        att = min(1.0, dt / 0.008)
        rem = (i1 - i) / SR
        rel = min(1.0, rem / rel_len) if rel_len > 0 else 1.0
        val = 0.0
        for mult, amp, dec in harmonics:
            val += amp * math.exp(-dt * dec) * math.sin(two_pi * f0 * mult * dt)
        # Subtle warm hammer woody transient in first 12ms
        if dt < 0.014:
            val += 0.16 * math.exp(-dt * 260.0) * math.sin(two_pi * f0 * 1.5 * dt)
        s = val * att * rel * 0.58
        L[i] += s * lg
        R[i] += s * rg


def add_string_pad(L: list[float], R: list[float], t0: float, midi_notes: list[float], dur: float, amp: float = 0.11, attack: float = 0.9, release: float = 1.1) -> None:
    """Lush stereo orchestral string pad with gentle vibrato & warm low-pass harmonic rolloff."""
    i0 = max(0, int(round(t0 * SR)))
    i1 = min(len(L), int(round((t0 + dur) * SR)))
    if i1 <= i0:
        return
    two_pi = 2.0 * math.pi
    freqs = [midi_to_hz(m) for m in midi_notes]
    inv_n = 1.0 / max(1, len(freqs))
    for i in range(i0, i1):
        dt = (i - i0) / SR
        rem = (i1 - i) / SR
        env = min(1.0, dt / max(0.05, attack)) * min(1.0, rem / max(0.05, release))
        vib = 1.0 + 0.0032 * math.sin(two_pi * 5.1 * dt)
        sl = 0.0
        sr = 0.0
        for idx, f in enumerate(freqs):
            f_l = f * vib * (1.0 - 0.0014 * ((idx % 2) * 2 - 1))
            f_r = f * vib * (1.0 + 0.0016 * ((idx % 2) * 2 - 1))
            sl += (math.sin(two_pi * f_l * dt) + 0.36 * math.sin(two_pi * 2.0 * f_l * dt) + 0.14 * math.sin(two_pi * 3.0 * f_l * dt))
            sr += (math.sin(two_pi * f_r * dt) + 0.36 * math.sin(two_pi * 2.0 * f_r * dt) + 0.14 * math.sin(two_pi * 3.0 * f_r * dt))
        L[i] += sl * inv_n * env * amp
        R[i] += sr * inv_n * env * amp


def add_bell_chime(L: list[float], R: list[float], t0: float, midi: float, dur: float, vel: float = 0.24, pan: float = 0.0) -> None:
    """Crystalline celesta / tubular bell with authentic metallic partial ratios."""
    f0 = midi_to_hz(midi)
    i0 = max(0, int(round(t0 * SR)))
    i1 = min(len(L), int(round((t0 + dur) * SR)))
    if i1 <= i0:
        return
    lg = vel * math.cos((pan + 1.0) * math.pi * 0.25)
    rg = vel * math.sin((pan + 1.0) * math.pi * 0.25)
    partials = [(1.0, 1.0, 1.6), (2.756, 0.38, 3.2), (5.404, 0.15, 5.4), (8.93, 0.05, 8.2)]
    two_pi = 2.0 * math.pi
    for i in range(i0, i1):
        dt = (i - i0) / SR
        att = min(1.0, dt / 0.004)
        rem = (i1 - i) / SR
        rel = min(1.0, rem / 0.18)
        v = 0.0
        for mult, a, dec in partials:
            v += a * math.exp(-dt * dec) * math.sin(two_pi * f0 * mult * dt)
        s = v * att * rel * 0.65
        L[i] += s * lg
        R[i] += s * rg


def apply_stereo_reverb(L: list[float], R: list[float], wet: float = 0.26) -> tuple[list[float], list[float]]:
    """Warm multi-tap Schroeder-inspired stereo hall reverb."""
    n = len(L)
    outL = L[:]
    outR = R[:]
    taps_l = [(int(0.0297 * SR), 0.42), (int(0.0431 * SR), 0.34), (int(0.0617 * SR), 0.26), (int(0.0893 * SR), 0.18)]
    taps_r = [(int(0.0319 * SR), 0.42), (int(0.0473 * SR), 0.34), (int(0.0671 * SR), 0.26), (int(0.0953 * SR), 0.18)]
    for d, g in taps_l:
        for i in range(d, n):
            outL[i] += L[i - d] * g * wet + R[i - d] * g * wet * 0.25
    for d, g in taps_r:
        for i in range(d, n):
            outR[i] += R[i - d] * g * wet + L[i - d] * g * wet * 0.25
    return outL, outR


def finalize_and_write_wav(L: list[float], R: list[float], out_path: Path, fade_in: float = 0.04, fade_out: float = 0.35, target_rms: float = 0.16) -> None:
    """Applies fade-in/out, RMS loudness targeting, soft true-peak limiter (< -1.0 dBFS), and writes 48kHz 16-bit WAV."""
    n = len(L)
    fi = max(1, int(round(fade_in * SR)))
    fo = max(1, int(round(fade_out * SR)))
    for i in range(min(fi, n)):
        g = i / fi
        L[i] *= g
        R[i] *= g
    for i in range(max(0, n - fo), n):
        g = (n - 1 - i) / fo
        L[i] *= g
        R[i] *= g

    # RMS normalization with ceiling protection
    sq = sum(x * x for x in L) + sum(x * x for x in R)
    rms = math.sqrt(sq / max(1, 2 * n))
    gain = min(4.0, target_rms / max(1e-6, rms))
    peak = max(max(abs(x) for x in L), max(abs(x) for x in R)) * gain
    if peak > 0.88:
        gain *= 0.88 / peak

    out_path.parent.mkdir(parents=True, exist_ok=True)
    buf = bytearray(n * 4)
    for i in range(n):
        vl = math.tanh(L[i] * gain * 1.05) * 0.88
        vr = math.tanh(R[i] * gain * 1.05) * 0.88
        il = max(-32767, min(32767, int(round(vl * 32767.0))))
        ir = max(-32767, min(32767, int(round(vr * 32767.0))))
        struct.pack_into("<hh", buf, i * 4, il, ir)

    with wave.open(str(out_path), "wb") as wf:
        wf.setnchannels(2)
        wf.setsampwidth(2)
        wf.setframerate(SR)
        wf.writeframes(buf)


def probe_audio_metrics(wav_path: Path) -> dict:
    pr = json.loads(
        subprocess.check_output(
            ["ffprobe", "-v", "error", "-print_format", "json", "-show_format", "-show_streams", str(wav_path)],
            text=True,
        )
    )
    st = pr["streams"][0]
    vol_out = subprocess.run(
        ["ffmpeg", "-hide_banner", "-i", str(wav_path), "-af", "volumedetect", "-f", "null", "-"],
        capture_output=True,
        text=True,
        check=True,
    ).stderr
    mean_m = re.search(r"mean_volume:\s*([-\d.]+)\s*dB", vol_out)
    max_m = re.search(r"max_volume:\s*([-\d.]+)\s*dB", vol_out)
    sha = hashlib.sha256(wav_path.read_bytes()).hexdigest()
    return {
        "fileName": wav_path.name,
        "mimeType": "audio/wav",
        "codec": st.get("codec_name"),
        "sampleRate": int(st.get("sample_rate", SR)),
        "channels": int(st.get("channels", 2)),
        "durationSec": round(float(st.get("duration") or pr["format"]["duration"]), 3),
        "bytes": wav_path.stat().st_size,
        "meanVolumeDb": float(mean_m.group(1)) if mean_m else None,
        "maxVolumeDb": float(max_m.group(1)) if max_m else None,
        "license": "MIT",
        "commercialUseAllowed": True,
        "openSourceRedistributionAllowed": True,
        "source": "Canvloom Original Programmatic Composition (scripts/generate_user_template_audio.py)",
        "sha256": sha,
    }


def build_star_rain_audio() -> None:
    out_dir = AUDIO_ROOT / "star_rain_newyear"
    out_dir.mkdir(parents=True, exist_ok=True)
    dur = 16.05

    # 1. BGM Candidate A: Warm Acoustic Piano & Lush Strings (Db Major / Bb Minor, 16.05s)
    L, R = new_stereo(dur)
    # 0.0s - 3.0s: Anticipatory Bbm9 piano & warm low string bed
    add_string_pad(L, R, 0.0, [46, 53, 58, 61, 65], 3.4, amp=0.10, attack=0.45, release=0.8)
    for idx, m in enumerate([46, 58, 61, 65, 68]):
        add_piano_note(L, R, 0.0 + idx * 0.04, m, 2.8, vel=0.22, pan=-0.2 + idx * 0.1)
    add_piano_note(L, R, 1.5, 65, 1.6, vel=0.18, pan=0.15)
    add_piano_note(L, R, 2.25, 68, 1.4, vel=0.20, pan=0.25)

    # 3.0s - 5.2s: "2027" arrives — radiant Gbmaj7 lift
    add_string_pad(L, R, 3.0, [42, 54, 58, 61, 65], 2.6, amp=0.13, attack=0.4, release=0.8)
    for idx, m in enumerate([42, 54, 61, 65, 70, 73]):
        add_piano_note(L, R, 3.0 + idx * 0.06, m, 2.4, vel=0.25, pan=-0.25 + idx * 0.1)

    # 5.2s - 8.0s: "新年快乐" — joyful Dbmaj7 arpeggio
    add_string_pad(L, R, 5.2, [49, 56, 61, 65, 68], 3.1, amp=0.14, attack=0.45, release=0.8)
    for idx, m in enumerate([49, 56, 61, 65, 68, 73, 77]):
        add_piano_note(L, R, 5.2 + idx * 0.22, m, 2.2, vel=0.23, pan=-0.3 + idx * 0.1)

    # 8.0s - 10.7s: "岁岁安康" — warm Abadd9 harmonic warmth
    add_string_pad(L, R, 8.0, [44, 56, 60, 63, 68], 3.0, amp=0.15, attack=0.45, release=0.8)
    for idx, m in enumerate([44, 56, 60, 63, 68, 72, 75]):
        add_piano_note(L, R, 8.0 + idx * 0.22, m, 2.2, vel=0.23, pan=0.3 - idx * 0.1)

    # 10.7s - 14.4s: "事事顺意" & 12.8s midnight sparkle -> 14.4s emotional piano + string climax
    add_string_pad(L, R, 10.7, [42, 54, 58, 61, 65, 73], 3.8, amp=0.16, attack=0.5, release=1.0)
    for idx, m in enumerate([42, 54, 61, 65, 70, 73]):
        add_piano_note(L, R, 10.7 + idx * 0.18, m, 2.4, vel=0.24, pan=-0.2 + idx * 0.08)
    add_bell_chime(L, R, 12.8, 85, 2.6, vel=0.24, pan=0.0)
    add_bell_chime(L, R, 12.85, 73, 2.6, vel=0.20, pan=-0.15)
    # 14.4s grand warm resolution Dbmaj9 -> gentle fade 15.0..16.05s
    add_string_pad(L, R, 14.0, [37, 49, 56, 61, 65, 68, 75], 2.05, amp=0.19, attack=0.35, release=1.05)
    for idx, m in enumerate([37, 49, 61, 65, 68, 73, 75]):
        add_piano_note(L, R, 14.4 + idx * 0.03, m, 1.65, vel=0.27, pan=-0.25 + idx * 0.08)

    L, R = apply_stereo_reverb(L, R, wet=0.28)
    finalize_and_write_wav(L, R, out_dir / "bgm.wav", fade_in=0.12, fade_out=1.05, target_rms=0.15)

    # 2. BGM Candidate B: Ethereal Celesta & Ambient Strings (16.05s)
    Lb, Rb = new_stereo(dur)
    add_string_pad(Lb, Rb, 0.0, [46, 53, 61, 68], 5.4, amp=0.11, attack=0.6, release=1.0)
    add_string_pad(Lb, Rb, 5.2, [49, 56, 65, 73], 5.8, amp=0.13, attack=0.6, release=1.0)
    add_string_pad(Lb, Rb, 10.7, [49, 56, 61, 68, 75], 5.35, amp=0.15, attack=0.6, release=1.05)
    cel_notes = [73, 77, 80, 85, 80, 77, 75, 80, 84, 87, 85, 80, 77, 73, 85, 87]
    for idx, m in enumerate(cel_notes):
        t_n = idx * 0.92
        if t_n < 14.8:
            add_bell_chime(Lb, Rb, t_n, m, 2.0, vel=0.20, pan=math.sin(idx) * 0.35)
    Lb, Rb = apply_stereo_reverb(Lb, Rb, wet=0.34)
    finalize_and_write_wav(Lb, Rb, out_dir / "bgm_candidate_b.wav", fade_in=0.15, fade_out=1.05, target_rms=0.14)

    # 3. SFX: countdown.wav (3.0s — 3 crisp warm electronic ticks + sub-pulses at 0.0s, 1.0s, 2.0s)
    cL, cR = new_stereo(3.0)
    for beat in (0.0, 1.0, 2.0):
        add_bell_chime(cL, cR, beat, 85 if beat < 2.0 else 90, 0.22, vel=0.30, pan=0.0)
        # Warm low-end sub pulse
        i0 = int(round(beat * SR))
        for k in range(int(0.18 * SR)):
            if i0 + k >= len(cL):
                break
            dt = k / SR
            sub = math.sin(2.0 * math.pi * (82.0 - 25.0 * dt) * dt) * math.exp(-dt * 18.0) * 0.35
            cL[i0 + k] += sub
            cR[i0 + k] += sub
    finalize_and_write_wav(cL, cR, out_dir / "countdown.wav", fade_in=0.005, fade_out=0.15, target_rms=0.12)

    # 4. SFX: midnight_chime.wav (2.4s — warm resonant midnight bell chord)
    mL, mR = new_stereo(2.4)
    add_bell_chime(mL, mR, 0.0, 73, 2.35, vel=0.32, pan=-0.1)
    add_bell_chime(mL, mR, 0.02, 85, 2.30, vel=0.26, pan=0.1)
    add_bell_chime(mL, mR, 0.05, 80, 2.25, vel=0.20, pan=0.0)
    mL, mR = apply_stereo_reverb(mL, mR, wet=0.32)
    finalize_and_write_wav(mL, mR, out_dir / "midnight_chime.wav", fade_in=0.005, fade_out=0.4, target_rms=0.14)

    # 5. SFX: particle_air.wav (1.4s — velvety harmonic air shimmer for particle text formation)
    pL, pR = new_stereo(1.4)
    rng = random.Random(20270101)
    prev_l = 0.0
    prev_r = 0.0
    for i in range(len(pL)):
        dt = i / SR
        env = math.sin(math.pi * min(1.0, dt / 1.4)) ** 1.6
        # Gentle low-pass filtered air swoosh
        wl = rng.uniform(-1.0, 1.0)
        wr = rng.uniform(-1.0, 1.0)
        prev_l = prev_l * 0.92 + wl * 0.08
        prev_r = prev_r * 0.92 + wr * 0.08
        pL[i] += prev_l * env * 0.35
        pR[i] += prev_r * env * 0.35
    add_bell_chime(pL, pR, 0.12, 89, 1.1, vel=0.14, pan=-0.2)
    add_bell_chime(pL, pR, 0.24, 92, 1.0, vel=0.12, pan=0.2)
    pL, pR = apply_stereo_reverb(pL, pR, wet=0.30)
    finalize_and_write_wav(pL, pR, out_dir / "particle_air.wav", fade_in=0.05, fade_out=0.3, target_rms=0.10)

    tracks = [probe_audio_metrics(out_dir / fn) for fn in ("bgm.wav", "bgm_candidate_b.wav", "countdown.wav", "midnight_chime.wav", "particle_air.wav")]
    manifest = {
        "schemaVersion": "1.0",
        "templateId": "tpl-star-rain-newyear",
        "durationSec": 16.05,
        "license": "MIT",
        "commercialUseAllowed": True,
        "openSourceRedistributionAllowed": True,
        "generatedAtUtc": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "events": [
            {"timeSec": 0.0, "event": "piano_chord_start", "track": "bgm.wav"},
            {"timeSec": 0.0, "event": "countdown_ticks", "track": "countdown.wav"},
            {"timeSec": 3.0, "event": "year_particles_form", "track": "particle_air.wav"},
            {"timeSec": 5.2, "event": "greeting1_form", "track": "particle_air.wav"},
            {"timeSec": 8.0, "event": "greeting2_form", "track": "particle_air.wav"},
            {"timeSec": 10.7, "event": "greeting3_form", "track": "particle_air.wav"},
            {"timeSec": 12.8, "event": "midnight_chime", "track": "midnight_chime.wav"},
            {"timeSec": 14.4, "event": "strings_piano_climax", "track": "bgm.wav"},
            {"timeSec": 15.0, "event": "gentle_fade_out", "track": "bgm.wav"},
        ],
        "tracks": tracks,
    }
    (out_dir / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"[OK] Generated Star Rain New Year MIT audio ({len(tracks)} WAVs) -> {out_dir}")


def build_christmas_audio() -> None:
    out_dir = AUDIO_ROOT / "christmas_code_letter"
    out_dir.mkdir(parents=True, exist_ok=True)
    dur = 22.0

    # 1. BGM Candidate A: Gentle Music-Box Piano, Low Sleigh Bells & Warm Strings (F Major, 22.0s)
    L, R = new_stereo(dur)
    # 0.0s - 3.55s: Tender Fmaj7 piano intro
    add_string_pad(L, R, 0.0, [41, 53, 57, 60, 64], 3.9, amp=0.09, attack=0.5, release=0.9)
    for idx, (t_n, m) in enumerate([(0.0, 53), (0.05, 60), (0.10, 64), (0.15, 69), (1.1, 67), (1.8, 65), (2.6, 64)]):
        add_piano_note(L, R, t_n, m, 2.2, vel=0.22, pan=-0.2 + (idx % 4) * 0.12)

    # 3.55s - 7.0s: Christmas tree spiral ascent (Dm9 -> Bbmaj7)
    add_string_pad(L, R, 3.55, [50, 57, 60, 64, 69], 3.8, amp=0.12, attack=0.5, release=0.9)
    for idx, m in enumerate([50, 57, 62, 65, 69, 72, 74, 77]):
        add_piano_note(L, R, 3.55 + idx * 0.38, m, 2.2, vel=0.22, pan=-0.3 + idx * 0.08)

    # 7.0s - 13.4s: Heart lights up (7.0s) + first wishes (9.4s) — glowing Bbmaj7 -> C9 -> Fmaj7
    add_string_pad(L, R, 7.0, [46, 53, 58, 62, 65], 3.2, amp=0.14, attack=0.45, release=0.9)
    add_bell_chime(L, R, 7.0, 81, 2.4, vel=0.24, pan=0.0)
    add_bell_chime(L, R, 7.08, 86, 2.2, vel=0.20, pan=0.15)
    add_string_pad(L, R, 9.4, [48, 55, 60, 64, 67], 4.0, amp=0.13, attack=0.5, release=1.0)
    for idx, m in enumerate([58, 62, 65, 69, 72, 76, 77, 72]):
        add_piano_note(L, R, 7.4 + idx * 0.65, m, 2.3, vel=0.22, pan=0.25 - idx * 0.07)

    # 13.4s - 15.3s: Intimate letter pause (soft solo piano)
    add_piano_note(L, R, 13.4, 65, 2.2, vel=0.19, pan=-0.1)
    add_piano_note(L, R, 14.3, 64, 2.0, vel=0.17, pan=0.1)

    # 15.3s - 22.0s: Gift appears (15.3s), opens (17.0s), Merry Christmas finale (19.1s) -> fade (21.0..22.0s)
    add_string_pad(L, R, 15.3, [46, 53, 58, 62, 69], 3.8, amp=0.14, attack=0.5, release=1.0)
    add_string_pad(L, R, 18.8, [41, 53, 57, 60, 64, 69, 72], 3.2, amp=0.17, attack=0.45, release=1.2)
    for idx, m in enumerate([53, 60, 65, 69, 72, 77, 81]):
        add_piano_note(L, R, 19.1 + idx * 0.14, m, 2.6, vel=0.24, pan=-0.25 + idx * 0.08)
    add_bell_chime(L, R, 19.1, 89, 2.6, vel=0.22, pan=0.0)
    add_bell_chime(L, R, 19.45, 84, 2.3, vel=0.18, pan=-0.2)

    L, R = apply_stereo_reverb(L, R, wet=0.30)
    finalize_and_write_wav(L, R, out_dir / "bgm.wav", fade_in=0.15, fade_out=1.0, target_rms=0.15)

    # 2. BGM Candidate B: Delicate Harp/Celesta Lullaby & Warm Cello (22.0s)
    Lb, Rb = new_stereo(dur)
    add_string_pad(Lb, Rb, 0.0, [41, 53, 60], 7.4, amp=0.11, attack=0.7, release=1.1)
    add_string_pad(Lb, Rb, 7.0, [46, 53, 62, 65], 7.0, amp=0.12, attack=0.7, release=1.1)
    add_string_pad(Lb, Rb, 14.0, [41, 53, 57, 64, 69], 8.0, amp=0.14, attack=0.7, release=1.2)
    lullaby = [77, 81, 84, 81, 79, 77, 74, 77, 81, 86, 84, 81, 79, 77, 72, 77, 81, 84, 89]
    for idx, m in enumerate(lullaby):
        t_n = idx * 1.08
        if t_n < 20.6:
            add_bell_chime(Lb, Rb, t_n, m, 2.2, vel=0.19, pan=math.cos(idx) * 0.3)
    Lb, Rb = apply_stereo_reverb(Lb, Rb, wet=0.34)
    finalize_and_write_wav(Lb, Rb, out_dir / "bgm_candidate_b.wav", fade_in=0.2, fade_out=1.0, target_rms=0.14)

    # 3. SFX: star_drop.wav (1.4s — celestial glissando drop chime)
    sL, sR = new_stereo(1.4)
    for idx, m in enumerate([96, 93, 89, 86, 81]):
        add_bell_chime(sL, sR, idx * 0.09, m, 0.9, vel=0.20, pan=-0.2 + idx * 0.1)
    sL, sR = apply_stereo_reverb(sL, sR, wet=0.32)
    finalize_and_write_wav(sL, sR, out_dir / "star_drop.wav", fade_in=0.01, fade_out=0.3, target_rms=0.13)

    # 4. SFX: ripple.wav (1.6s — organic water droplet pitch-bend plunk + harmonic liquid shimmer)
    rL, rR = new_stereo(1.6)
    two_pi = 2.0 * math.pi
    for drop_t, base_f, pan in [(0.0, 520.0, 0.0), (0.28, 660.0, -0.18), (0.58, 780.0, 0.18)]:
        i0 = int(round(drop_t * SR))
        for k in range(int(0.45 * SR)):
            if i0 + k >= len(rL):
                break
            dt = k / SR
            # Rising bubble-drop frequency sweep (authentic water-drop physics)
            freq = base_f * (1.0 + 1.35 * (1.0 - math.exp(-dt * 24.0)))
            env = math.exp(-dt * 11.0) * min(1.0, dt / 0.004)
            v = math.sin(two_pi * freq * dt) * env * 0.34
            rL[i0 + k] += v * (0.7 - pan * 0.3)
            rR[i0 + k] += v * (0.7 + pan * 0.3)
    rL, rR = apply_stereo_reverb(rL, rR, wet=0.35)
    finalize_and_write_wav(rL, rR, out_dir / "ripple.wav", fade_in=0.005, fade_out=0.35, target_rms=0.12)

    # 5. SFX: gift_open.wav (1.8s — warm ribbon pop + major-9th music-box sparkle)
    gL, gR = new_stereo(1.8)
    for idx, m in enumerate([77, 81, 84, 88, 91, 96]):
        add_bell_chime(gL, gR, idx * 0.075, m, 1.3, vel=0.22, pan=-0.25 + idx * 0.1)
    gL, gR = apply_stereo_reverb(gL, gR, wet=0.32)
    finalize_and_write_wav(gL, gR, out_dir / "gift_open.wav", fade_in=0.005, fade_out=0.35, target_rms=0.13)

    tracks = [probe_audio_metrics(out_dir / fn) for fn in ("bgm.wav", "bgm_candidate_b.wav", "star_drop.wav", "ripple.wav", "gift_open.wav")]
    manifest = {
        "schemaVersion": "1.0",
        "templateId": "tpl-christmas-code-letter",
        "durationSec": 22.0,
        "license": "MIT",
        "commercialUseAllowed": True,
        "openSourceRedistributionAllowed": True,
        "generatedAtUtc": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "events": [
            {"timeSec": 0.0, "event": "gentle_piano_intro", "track": "bgm.wav"},
            {"timeSec": 2.0, "event": "star_drop_impact", "track": "star_drop.wav"},
            {"timeSec": 2.05, "event": "water_ripple", "track": "ripple.wav"},
            {"timeSec": 3.55, "event": "tree_particles_rise", "track": "bgm.wav"},
            {"timeSec": 7.0, "event": "treetop_heart_lit", "track": "bgm.wav"},
            {"timeSec": 9.4, "event": "first_wishes_appear", "track": "bgm.wav"},
            {"timeSec": 13.4, "event": "letter_pause", "track": "bgm.wav"},
            {"timeSec": 15.3, "event": "gift_appear", "track": "gift_open.wav"},
            {"timeSec": 17.0, "event": "gift_open", "track": "gift_open.wav"},
            {"timeSec": 19.1, "event": "merry_christmas_particles", "track": "gift_open.wav"},
            {"timeSec": 21.0, "event": "piano_bells_fade_out", "track": "bgm.wav"},
        ],
        "tracks": tracks,
    }
    (out_dir / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"[OK] Generated Christmas Code Letter MIT audio ({len(tracks)} WAVs) -> {out_dir}")


if __name__ == "__main__":
    build_star_rain_audio()
    build_christmas_audio()
