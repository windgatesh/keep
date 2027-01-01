const steps = [1, 2, 3, 4, 5, 6, 8, 10];

export function niceTop(highest: number): number {
  const size = 10 ** Math.max(0, Math.floor(Math.log10(Math.max(highest, 1))));
  const step = steps.find((candidate) => candidate * size >= highest) ?? 10;

  return Math.max(4, step * size);
}
