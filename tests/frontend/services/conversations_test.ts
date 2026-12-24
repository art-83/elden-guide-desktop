import { useConversations } from "../../../src/views/composables/useConversations.ts";
import {liveTranscript,sendVoiceText} from "../../../src/views/services/voice.ts";
import { conversations } from "../../../src/views/services/conversations.ts";

Deno.test("Managing the local thread never starts a voice call", async () => {
  const calls: unknown[] = [];
  const host = globalThis as typeof globalThis & { go?: unknown };
  const old = host.go;
  try {
    host.go = {
      functions: {
        FunctionInterface: {
          Execute: (name: string, args: unknown[]) => {
            calls.push([name, args]);
            return Promise.resolve([]);
          },
        },
      },
    };
    await conversations.list();
    await conversations.read("id");
    await conversations.rename("id", "Journey");
    await conversations.remove("id");
    await liveTranscript();await sendVoiceText("hello");
    const expected = [
      ["conversations.list", []],
      ["conversations.read", ["id"]],
      ["conversations.rename", ["id", "Journey"]],
      ["conversations.delete", ["id"]],
      ["voice.state",["transcript"]],["voice.send",["hello"]],
    ];
    if (JSON.stringify(calls) !== JSON.stringify(expected)) {
      throw Error(JSON.stringify(calls));
    }
  } finally {
    host.go = old;
  }
});

Deno.test("Refresh opens the requested conversation or an empty session", async () => {
  const host = globalThis as typeof globalThis & { go?: unknown };
  const old = host.go;
  try {
    host.go = {
      functions: {
        FunctionInterface: {
          Execute: (name: string, args: unknown[]) =>
            Promise.resolve(
              name === "conversations.list"
                ? [{ id: "call", title: "Call", count: 1, updated: "" }]
                : [{ role: "user", text: args[0] }],
            ),
        },
      },
    };
    const page = useConversations();
    for (const [id, want] of [[undefined, ""], ["call", "call"], [undefined, "call"], ["deleted", ""]]) {
      await page.refresh(id);
      if (page.selected.value !== want || (page.lines.value[0]?.text ?? "") !== want) {
        throw Error(`${id}: ${page.selected.value}`);
      }
    }
  } finally {
    host.go = old;
  }
});
