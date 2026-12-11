// HTML과 앱 아이콘 manifest가 실제 배포 자산을 참조하는지 검증한다.
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { expect, it } from "vitest";

const publicRoot = resolve(process.cwd(), "public");
it("문서 제목과 favicon·Apple·manifest가 배포 가능한 파일로 연결된다", async () => {
  const html = await readFile(resolve(process.cwd(), "index.html"), "utf8");
  const doc = new DOMParser().parseFromString(html, "text/html");
  expect(doc.title).toBe("ModuDock");
  const links = [
    doc.querySelector('link[rel="icon"][type="image/svg+xml"]'),
    doc.querySelector('link[rel="icon"][href*="favicon.ico"]'),
    doc.querySelector('link[rel="apple-touch-icon"]'),
    doc.querySelector('link[rel="manifest"]'),
  ];
  for (const link of links) {
    expect(link).not.toBeNull();
    const path = link!.getAttribute("href")!.split("?")[0].replace(/^\//, "");
    expect((await readFile(resolve(publicRoot, path))).length).toBeGreaterThan(0);
  }
  expect(doc.querySelector('meta[name="theme-color"]')?.getAttribute("content")).toBe("#101e37");
});

it("manifest 아이콘과 로고는 로컬 파일이며 SVG에 능동 콘텐츠가 없다", async () => {
  const manifest = JSON.parse(await readFile(resolve(publicRoot, "site.webmanifest"), "utf8"));
  expect(manifest.name).toBe("ModuDock");
  expect(manifest.icons).toHaveLength(4);
  for (const icon of manifest.icons) {
    expect(icon.src).not.toMatch(/^(https?:|data:|\/\/)/i);
    const content = await readFile(resolve(publicRoot, icon.src));
    expect(content.subarray(0, 8).toString("hex")).toBe("89504e470d0a1a0a");
  }
  for (const path of ["branding/modudock-logo.svg", "branding/modudock-symbol.svg", "favicon.svg"]) {
    const svg = await readFile(resolve(publicRoot, path), "utf8");
    expect(svg).toContain("<svg");
    expect(svg).not.toMatch(/<script\b|<foreignObject\b|\son\w+\s*=|(?:href|src)\s*=\s*["'](?:https?:|data:|\/\/)/i);
  }
});
