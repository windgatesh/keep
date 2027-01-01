type Listener = () => void;

const lifetime = 3200;
const listeners = new Set<Listener>();

let current = "";
let timer: ReturnType<typeof setTimeout> | undefined;

function publish(text: string) {
  current = text;
  listeners.forEach((listener) => listener());
}

export function toast(text: string) {
  clearTimeout(timer);
  publish(text);
  timer = setTimeout(() => publish(""), lifetime);
}

export function clearToast() {
  if (current) {
    publish("");
  }
}

export function subscribeToast(listener: Listener) {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

export function currentToast(): string {
  return current;
}
