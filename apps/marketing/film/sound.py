"""The film's sound track, made here from sine waves and noise, so nobody else holds rights in it.

    python3 sound.py cues.json film.wav

`cues.json` comes from `render.mjs --cues`. The music runs at 120 beats a minute like the
picture: a beat is half a second and a bar two. Needs numpy only.
"""

import json
import sys
import wave

import numpy as np

RATE = 48000
BEAT = 0.5
rng = np.random.default_rng(7)


def seconds(n):
    return np.arange(int(n * RATE)) / RATE


def hz(note):
    """A MIDI note number as a frequency."""
    return 440.0 * 2 ** ((note - 69) / 12)


def shape(t, attack, decay):
    """A short rise, then an exponential fall."""
    return np.minimum(1, t / max(attack, 1e-4)) * np.exp(-np.maximum(0, t - attack) / decay)


def one_pole(x, cutoff):
    """A gentle low-pass; `cutoff` is a frequency or one per sample. Works in short blocks."""
    # A moving cutoff needs short steps; a fixed one can take longer ones.
    size = 256 if np.isscalar(cutoff) else 64
    cut = np.broadcast_to(np.asarray(cutoff, dtype=float), x.shape)
    out = np.empty_like(x)
    state = 0.0
    for start in range(0, len(x), size):
        block = x[start : start + size]
        a = 1 - np.exp(-2 * np.pi * min(cut[start], RATE * 0.45) / RATE)
        k = np.arange(len(block))
        powers = (1 - a) ** k
        response = a * np.convolve(block, powers)[: len(block)]
        out[start : start + size] = response + state * (1 - a) ** (k + 1)
        state = out[start + len(block) - 1]
    return out


def low(x, cutoff, poles=2):
    for _ in range(poles):
        x = one_pole(x, cutoff)
    return x


def high(x, cutoff):
    return x - one_pole(x, cutoff)


def noise(n):
    return rng.uniform(-1, 1, int(n * RATE))


class Track:
    """A stereo line that sounds are laid on."""

    def __init__(self, length):
        self.data = np.zeros((int(length * RATE), 2))

    def add(self, at, sound, gain=1.0, pan=0.0):
        start = int(at * RATE)
        if sound.ndim == 1:
            left, right = np.cos((pan + 1) * np.pi / 4), np.sin((pan + 1) * np.pi / 4)
            sound = np.stack([sound * left, sound * right], axis=1) * np.sqrt(2)
        end = min(len(self.data), start + len(sound))
        if start < end:
            self.data[start:end] += sound[: end - start] * gain


# --- instruments --------------------------------------------------------------------------------


def kick():
    t = seconds(0.42)
    sweep = 46 + 120 * np.exp(-t / 0.022)
    body = np.sin(2 * np.pi * np.cumsum(sweep) / RATE) * shape(t, 0.001, 0.13)
    click = high(noise(0.42), 2500) * np.exp(-t / 0.003) * 0.25
    return np.tanh(1.7 * (body + click)) * 0.85


def clap():
    t = seconds(0.32)
    hits = sum(np.exp(-np.maximum(0, t - d) / 0.007) * (t >= d) for d in (0, 0.011, 0.022))
    tail = np.exp(-t / 0.075)
    return high(low(noise(0.32), 7000, 1), 900) * (hits * 0.5 + tail * 0.6) * 0.75


def hat(length=0.035):
    t = seconds(0.16)
    return high(high(noise(0.16), 7000), 7000) * np.exp(-t / length) * 0.7


def bass(note, length):
    t = seconds(length)
    f = hz(note)
    wave_ = np.sin(2 * np.pi * f * t) + 0.35 * np.sin(4 * np.pi * f * t + 0.4)
    wave_ += 0.12 * np.sin(6 * np.pi * f * t)
    edge = np.minimum(1, t / 0.006) * np.minimum(1, (length - t) / 0.03)
    return np.tanh(1.3 * wave_) * edge * (0.55 + 0.45 * np.exp(-t / 0.2))


def pluck(note, length=0.9, bright=1.0):
    """A soft mallet: a sine bent by a faster sine that fades first."""
    t = seconds(length)
    f = hz(note)
    bend = 2.2 * bright * np.exp(-t / 0.07) * np.sin(2 * np.pi * f * 3.0 * t)
    tone = np.sin(2 * np.pi * f * t + bend) + 0.3 * np.sin(4 * np.pi * f * t) * np.exp(-t / 0.12)
    return tone * shape(t, 0.003, 0.24) * np.minimum(1, (length - t) / 0.05)


def keys(notes, length, bright=1.0):
    """Warm electric-piano chord in stereo."""
    t = seconds(length)
    out = np.zeros((len(t), 2))
    for i, note in enumerate(notes):
        f = hz(note)
        for side, detune in ((0, 0.9992), (1, 1.0008)):
            g = f * detune
            bend = 1.3 * bright * np.exp(-t / 0.35) * np.sin(2 * np.pi * g * t)
            ring = 0.16 * np.sin(2 * np.pi * g * 7 * t) * np.exp(-t / 0.05)
            out[:, side] += np.sin(2 * np.pi * g * t + bend) + ring
        edge = np.minimum(1, t / 0.008) * np.minimum(1, (length - t) / 0.12)
    return out / len(notes) * (edge * np.exp(-t / 1.6))[:, None]


def pad(notes, length, cutoff=1500.0):
    """Slow strings: a few detuned saws a side behind a low-pass."""
    t = seconds(length)
    out = np.zeros((len(t), 2))
    for note in notes:
        for side in (0, 1):
            for cents in (-9, -2, 6):
                f = hz(note) * 2 ** ((cents + side * 3) / 1200)
                out[:, side] += 2 * ((t * f + rng.random()) % 1) - 1
    edge = np.minimum(1, t / 0.35) * np.minimum(1, (length - t) / 0.45)
    shaped = np.stack([low(out[:, k], cutoff) for k in (0, 1)], axis=1)
    return shaped / (len(notes) * 3) * np.clip(edge, 0, 1)[:, None] * 1.6


# --- the picture's sounds -------------------------------------------------------------------------


def swoosh(length, start, peak, end, at=0.55):
    """Noise whose colour rises and falls, like something passing by."""
    t = seconds(length)
    p = t / length
    colour = np.where(p < at, start + (peak - start) * (p / at) ** 2, peak + (end - peak) * ((p - at) / (1 - at)))
    loud = np.where(p < at, (p / at) ** 2.2, (1 - (p - at) / (1 - at)) ** 1.6)
    body = low(noise(length), colour, 2)
    turn = np.linspace(-0.7, 0.7, len(t))
    left, right = np.cos((turn + 1) * np.pi / 4), np.sin((turn + 1) * np.pi / 4)
    return np.stack([body * loud * left, body * loud * right], axis=1) * 2.6


def blip(freq, length=0.12, drop=0.55):
    t = seconds(length)
    f = freq * (1 - drop + drop * np.exp(-t / 0.018) * 1.6)
    return np.sin(2 * np.pi * np.cumsum(f) / RATE) * shape(t, 0.002, length / 4)


def bell(note, length=1.1):
    t = seconds(length)
    f = hz(note)
    return sum(
        a * np.sin(2 * np.pi * f * r * t) * np.exp(-t / d)
        for r, a, d in ((1, 1, 0.4), (2, 0.45, 0.22), (3.01, 0.22, 0.1), (5.4, 0.1, 0.05))
    ) * np.minimum(1, t / 0.002)


def impact():
    t = seconds(2.6)
    boom = np.sin(2 * np.pi * np.cumsum(34 + 90 * np.exp(-t / 0.07)) / RATE) * np.exp(-t / 0.55)
    crack = low(noise(2.6), 900 + 7000 * np.exp(-t / 0.09), 2) * np.exp(-t / 0.32)
    return np.tanh(1.5 * boom + 0.9 * crack)


def rise(length, low_note, high_note):
    t = seconds(length)
    p = t / length
    f = hz(low_note) * (hz(high_note) / hz(low_note)) ** (p**1.6)
    tone = np.sin(2 * np.pi * np.cumsum(f) / RATE) * 0.35
    air = low(noise(length), 400 + 7000 * p**2, 2)
    return (tone + air) * p**1.8 * np.minimum(1, (length - t) / 0.02)


POPS = [76, 79, 81, 83, 86, 88]


def cue_sound(kind, index):
    if kind == "key":
        body = high(noise(0.05), 1800) * np.exp(-seconds(0.05) / 0.006)
        return body * 0.5 + blip(420 + 60 * (index % 5), 0.05) * 0.35, 0.34
    if kind == "pop":
        return blip(hz(POPS[index % len(POPS)] - 7), 0.16), 0.34
    if kind == "thump":
        return blip(190, 0.3, 0.72) + low(noise(0.3), 700) * np.exp(-seconds(0.3) / 0.03), 0.6
    if kind == "tick":
        return blip(1900, 0.04, 0.3) + high(noise(0.04), 3000) * np.exp(-seconds(0.04) / 0.004), 0.22
    if kind == "click":
        return high(noise(0.06), 1500) * np.exp(-seconds(0.06) / 0.008) + blip(300, 0.06), 0.4
    if kind == "ding":
        return bell([84, 88, 91, 86, 93][index % 5]), 0.17
    if kind == "send":
        return swoosh(0.38, 500, 5200, 2600, 0.5) * 0.55 + np.repeat(
            np.pad(blip(880, 0.2, -0.4), (0, int(0.38 * RATE) - int(0.2 * RATE)))[:, None], 2, 1
        ) * 0.5, 0.4
    if kind == "whoosh":
        return swoosh(0.85, 180, 3600, 300), 0.62
    if kind == "suck":
        return rise(0.7, 45, 81), 0.55
    if kind == "impact":
        return impact(), 0.8
    if kind == "fly":
        return swoosh(3.2, 250, 2400, 220, 0.45), 0.5
    if kind == "rise":
        return rise(1.4, 64, 88) * 0.8, 0.32
    raise ValueError(f"No sound for {kind}")


# A whoosh should be at its loudest on its cue, so it starts earlier.
LEAD = {"whoosh": 0.42, "fly": 0.2, "send": 0.1}

# --- the music --------------------------------------------------------------------------------------

# A minor, two seconds a chord: Am9, Fmaj9, Cmaj9, G6.
CHORDS = [
    (45, [57, 60, 64, 67, 71]),
    (41, [57, 60, 64, 65, 67]),
    (48, [55, 60, 64, 67, 71]),
    (43, [55, 59, 62, 64, 71]),
]
# The middle of the film climbs instead: Fmaj9, G6, Em7, Am9.
CLIMB = [CHORDS[1], CHORDS[3], (40, [55, 59, 62, 64, 67]), CHORDS[0]]
ARP = [0, 2, 4, 1, 3, 4, 2, 3, 0, 3, 4, 1, 2, 4, 3, 1]

# What each bar of two seconds plays, scene by scene. `tune` is the full groove with the melody,
# `lift` holds the drums back and rolls into the next scene.
PLAN = [
    *("intro", "intro", "groove", "lift"),  # too many tabs, the mark
    *("groove", "groove", "groove"),  # written once
    *("tune", "tune", "tune"),  # every network
    *("groove", "groove", "lift"),  # the calendar
    *("calm", "calm", "calm", "calm"),  # AI plans the videos
    *("tune", "tune", "tune", "lift"),  # AI answers the comments
    *("groove", "groove", "groove", "lift"),  # the phone
    *("build", "tune", "tune", "tune", "tune"),  # everything goes out, the numbers
    *("calm", "groove", "groove", "lift"),  # open source
    *("tune", "tune", "ending", "ending"),  # the end
]
CLIMBING = {*range(17, 25), *range(31, 34)}


def chord(bar):
    return CLIMB[(bar - 17) % 4] if bar in CLIMBING else CHORDS[(bar - 2) % 4]


# Three notes a bar, by the bar's lowest note.
MELODY = {45: (76, 79), 41: (81, 79), 48: (79, 76), 43: (74, 71), 40: (79, 83)}


def compose(length):
    drums, tune, low_end = Track(length), Track(length), Track(length)
    duck = np.ones(int(length * RATE))

    def hit(at, gain=0.9):
        drums.add(at, KICK, gain)
        # The rest breathes out under every kick.
        start = int(at * RATE)
        dip = 1 - 0.55 * np.exp(-seconds(0.36) / 0.11)
        end = min(len(duck), start + len(dip))
        duck[start:end] = np.minimum(duck[start:end], dip[: end - start])

    KICK, CLAP = kick(), clap()
    bars = int(length // 2)
    for bar in range(bars):
        at = bar * 2.0
        root, notes = chord(bar)
        part = PLAN[bar]
        intro, lift, calm, ending = (part == name for name in ("intro", "lift", "calm", "ending"))

        if intro:
            # A pulse and a chord that slowly opens.
            tune.add(at, pad(notes, 2.4, 420 + bar * 500), 0.3)
            for eighth in range(8):
                low_end.add(at + eighth * 0.25, bass(root, 0.16), 0.1 + 0.012 * eighth * (bar + 1))
                if bar == 1:
                    drums.add(at + eighth * 0.25, hat(0.02), 0.12 + 0.03 * eighth, 0.3 * (-1) ** eighth)
            continue

        tune.add(at, pad(notes, 2.5, 1100 if calm else 1700), 0.26 if calm else 0.3)
        if ending:
            if PLAN[bar - 1] != "ending":
                tune.add(at, keys([*CHORDS[2][1], 72, 76], 4.0, 1.2), 0.75)
                low_end.add(at, bass(36, 2.6), 0.5)
                hit(at)
            continue

        # Keys on the chord, with a push before the third beat.
        for offset, gain, hold in ((0, 0.6, 0.72), (0.75, 0.42, 0.5), (1.5, 0.36, 0.4)):
            tune.add(at + offset, keys(notes, hold + 0.35, 0.8), gain * (0.8 if calm else 1))

        steps = 16 if not calm else 8
        for step in range(steps):
            note = notes[ARP[(step + bar * 3) % 16] % len(notes)] + 12
            accent = 1.0 if step % 4 == 0 else 0.62
            tune.add(
                at + step * (2.0 / steps),
                pluck(note, 0.8, 0.7 if calm else 1.0),
                (0.2 if calm else 0.24) * accent,
                0.55 * np.sin(step * 2.4 + bar),
            )

        if calm:
            low_end.add(at, bass(root, 1.1), 0.4)
            low_end.add(at + 1.25, bass(root + 7, 0.3), 0.26)
            for beat in (1, 3):
                drums.add(at + beat * BEAT, hat(0.05), 0.34, 0.2)
            drums.add(at + 1.0, CLAP, 0.22)
            if PLAN[bar - 1] != "calm":
                hit(at)
            continue

        for eighth in range(8):
            if eighth % 2 == 1 or eighth == 0:
                pitch = root + (12 if eighth in (3, 7) else 0)
                low_end.add(at + eighth * 0.25, bass(pitch, 0.23), 0.46)
        if lift:
            # The bar before a new scene: the drums hold back, then roll.
            for beat in (0, 1):
                hit(at + beat * BEAT, 0.7)
            for i in range(8):
                drums.add(at + 1 + i * 0.125, CLAP, 0.1 + i * 0.045)
            continue
        if part == "build":
            for beat in range(2, 4):
                hit(at + beat * BEAT, 0.8)
        else:
            for beat in range(4):
                hit(at + beat * BEAT)
        for beat in (1, 3):
            drums.add(at + beat * BEAT, CLAP, 0.42)
        for sixteenth in range(16):
            if sixteenth % 4 == 2:
                drums.add(at + sixteenth * 0.125, hat(0.06), 0.62, 0.15)
            elif sixteenth % 2 == 1:
                drums.add(at + sixteenth * 0.125, hat(0.02), 0.24, -0.3)

        # A small tune over the loudest parts.
        if part == "tune":
            line = MELODY[root]
            tune.add(at, pluck(line[0] + 12, 1.2, 0.5), 0.2, -0.2)
            tune.add(at + 0.75, pluck(line[1] + 12, 1.2, 0.5), 0.2, 0.2)
            tune.add(at + 1.5, pluck(line[0] + 7, 0.9, 0.5), 0.15, 0.1)
    mix = tune.data * duck[:, None] + low_end.data * np.minimum(1, duck * 1.05)[:, None]
    return mix, drums.data


def room(x, length=1.7, wet=0.16):
    """A plain hall: the sound folded with fading noise."""
    t = seconds(length)
    tail = np.stack([low(noise(length), 4200, 1) * np.exp(-t / 0.42) for _ in range(2)], axis=1)
    tail *= np.minimum(1, t / 0.012)[:, None]
    size = 1 << int(np.ceil(np.log2(len(x) + len(tail))))
    out = np.empty_like(x)
    for k in (0, 1):
        spectrum = np.fft.rfft(x[:, k], size) * np.fft.rfft(tail[:, k], size)
        out[:, k] = np.fft.irfft(spectrum, size)[: len(x)]
    out *= np.sqrt(np.mean(x**2) / max(np.mean(out**2), 1e-12))
    return x + out * wet * 2.2


def limit(x, ceiling=0.89):
    """Turns loud moments down ahead of time instead of clipping them."""
    window = int(0.004 * RATE)
    peak = np.abs(x).max(axis=1)
    blocks = int(np.ceil(len(peak) / window))
    tops = np.array([peak[i * window : (i + 1) * window].max() for i in range(blocks)])
    held = np.array([tops[max(0, i - 1) : i + 3].max() for i in range(blocks)])
    want = np.minimum(1, ceiling / np.maximum(held, 1e-9))
    gain = np.empty(blocks)
    now = 1.0
    for i, value in enumerate(want):
        now = value if value < now else now + (value - now) * 0.03
        gain[i] = now
    at = (np.arange(blocks) + 0.5) * window
    return np.clip(x * np.interp(np.arange(len(x)), at, gain)[:, None], -ceiling, ceiling)


def main(cues_file, out_file):
    with open(cues_file) as file:
        film = json.load(file)
    length = film["length"]
    music, drums = compose(length)
    effects = Track(length)
    counts = {}
    for cue in film["cues"]:
        kind = cue["kind"]
        index = counts[kind] = counts.get(kind, -1) + 1
        sound, level = cue_sound(kind, index)
        effects.add(max(0, cue["at"] - LEAD.get(kind, 0)), sound, level * cue["v"], 0.35 * np.sin(index * 1.9))
    mix = room(music, wet=0.2) * 0.9 + room(drums, wet=0.05) * 0.8 + room(effects.data, wet=0.12) * 0.62
    mix = np.stack([high(mix[:, k], 28) for k in (0, 1)], axis=1)
    # More air on top, since all the instruments are soft ones.
    mix += 1.1 * np.stack([high(mix[:, k], 3200) for k in (0, 1)], axis=1)
    mix *= 0.17 / np.sqrt(np.mean(mix**2))
    # About -14 LUFS, the level video sites play at.
    mix = np.tanh(mix * 0.8) / 0.8
    fade = np.minimum(1, (length - np.arange(len(mix)) / RATE) / 1.2)
    mix = limit(mix) * np.clip(fade, 0, 1)[:, None]
    with wave.open(out_file, "wb") as file:
        file.setnchannels(2)
        file.setsampwidth(2)
        file.setframerate(RATE)
        file.writeframes((mix * 32767).astype("<i2").tobytes())
    print(f"{out_file}: {length} s, peak {np.abs(mix).max():.2f}, rms {np.sqrt(np.mean(mix ** 2)):.3f}")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
