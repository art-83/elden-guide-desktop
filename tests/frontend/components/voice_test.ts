import {
  answerStyle,
  meterPercent,
  portrait,
  saveAnswerStyle,
  speechMouth,
} from "../../../src/views/utils/voice.ts";

Deno.test("Melina follows remote speech independently of microphone mute", () => {
  const connected = {
    status: "connected",
    speaking: false,
    inputLevel: 0,
    outputLevel: 0,
    muted: false,
  } as const;
  if (portrait(connected) !== "listening") throw Error("Expected listening");
  if (portrait({ ...connected, muted: true }) !== "idle") {
    throw Error("Muted microphone");
  }
  for (const muted of [true, false]) {
    if (portrait({ ...connected, muted, speaking: true }) !== "speaking") {
      throw Error("Expected speaking");
    }
  }
  for (const status of ["idle", "connecting", "failed"] as const) {
    if (portrait({ ...connected, status, speaking: true }) !== "idle") {
      throw Error(status);
    }
  }
});

Deno.test("Audio meters stay in range even when a frame is missing", () => {
  for (
    const [level, value] of [[-1, 0], [0, 0], [0.546, 55], [1.1, 100], [NaN, 0]]
  ) {
    if (meterPercent(level) !== value) throw Error("Invalid level");
  }
});

Deno.test("opening Melina requests only the window, without starting a call", async () => {
  const host = globalThis as typeof globalThis & { go?: unknown };
  const calls: unknown[] = [];
  try {
    host.go = {
      functions: {
        FunctionInterface: {
          Execute(...args: unknown[]) {
            calls.push(args);
            return Promise.resolve();
          },
        },
      },
    };
    const { openVoice } = await import("../../../src/views/services/voice.ts");
    await openVoice();
    if (JSON.stringify(calls) !== '[["voice.open",[]]]') {
      throw Error(JSON.stringify(calls));
    }
  } finally {
    delete host.go;
  }
});

Deno.test("voice.start sends the selected CLI and defaults to Codex", async () => {
  const host = globalThis as typeof globalThis & { go?: unknown };
  const calls: unknown[] = [];
  try {
    host.go = {
      desktop: {
        Melina: {
          Execute(...args: unknown[]) {
            calls.push(args);
            return Promise.resolve();
          },
        },
      },
    };
    const { startVoice } = await import("../../../src/views/services/voice.ts");
    await startVoice("pt", "antigravity", "descriptive");
    await startVoice("en");
    if (
      JSON.stringify(calls) !==
        '[["voice.start",["pt","antigravity","descriptive"]],["voice.start",["en","codex","moderate"]]]'
    ) throw Error(JSON.stringify(calls));
  } finally {
    delete host.go;
  }
});

Deno.test("Lips follow syllable dips and break up sustained speech", () => {
  const mouth = speechMouth();
  const voice = {
    status: "connected",
    speaking: true,
    muted: true,
    inputLevel: 0,
    outputLevel: 0.8,
  } as const;
  const frames = [0.8, 0.6, 0.5, 0.8, 0.8, 0.8, 0.8, 0.8, 0.8].map((
    outputLevel,
    i,
  ) => mouth({ ...voice, outputLevel }, 80 * i));
  if (frames.map(Number).join("") !== "110111101") throw Error(frames.join());
  if (
    mouth({ ...voice, outputLevel: NaN, inputLevel: 1 }, 720) ||
    mouth({ ...voice, speaking: false }, 800) ||
    mouth({ ...voice, status: "idle" }, 880)
  ) throw Error("Stale speech");
  if (!mouth(voice, 900) || mouth({ ...voice, outputLevel: 0 }, 920)) {
    throw Error("Pause");
  }
});

Deno.test("the answer style is remembered and falls back to moderate", () => {
  const saved = new Map<string, string>();
  const storage = {
    getItem: (key: string) => saved.get(key) ?? null,
    setItem: (key: string, value: string) => void saved.set(key, value),
  };
  if (answerStyle(storage) !== "moderate") throw Error("Wrong default");
  saveAnswerStyle("descriptive", storage);
  if (answerStyle(storage) !== "descriptive") throw Error("Not remembered");
  saved.set("answer-style", "unknown");
  if (answerStyle(storage) !== "moderate") throw Error("Unknown style kept");
});
