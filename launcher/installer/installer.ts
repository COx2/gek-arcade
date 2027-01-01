import { defineProduct, importDirectory, loc, shortcutComponent, target } from "kompou";
import app from "../app.json";

// The definition of the installers of the launcher with all games inside. The .msi, the .pkg and the .dmg all come from
// this one file.
// The name and the version are in app.json, and the texts on the screen are in strings/ and pages/.
// Start it with arcade pack: cmd/build first puts the launcher and the games into build/staging/.

const mac = target() !== "msi";

const bundle = mac
  ? importDirectory(`../build/staging/macos/${app.name}.app`, { directory: "INSTALLFOLDER", feature: "Main", prefix: "App" })
  : undefined;

// The launcher looks for the games in the folder games next to it. On macOS they are inside the .app.
const games = mac
  ? undefined
  : importDirectory("../build/staging/windows/games", { directory: "GAMESFOLDER", feature: "Main", prefix: "Games" });

const shortcut = (directory: "ProgramMenuFolder" | "DesktopFolder") =>
  shortcutComponent({
    directory,
    feature: "Main",
    registryKey: `Software\\${app.maker}\\${app.exe}`,
    shortcuts: [
      { name: app.name, description: loc("Description"), target: { file: "LauncherExe" }, icon: "game.ico", workingDirectory: "INSTALLFOLDER" },
    ],
  });

export default defineProduct({
  product: {
    name: app.name,
    manufacturer: app.maker,
    version: app.version,
    upgradeCode: app.upgradeCode,
    scope: "perMachine",
  },
  majorUpgrade: { downgradeErrorMessage: loc("Downgrade") },
  icons: mac ? {} : { "game.ico": "../build/staging/icon.ico" },
  arp: { icon: "game.ico", comments: loc("Description") },
  directories: {
    INSTALLFOLDER: mac
      ? { parent: "MacApplicationsFolder", name: `${app.name}.app` }
      : { parent: "ProgramFiles64Folder", name: app.name },
    ...(bundle ? bundle.directories : {}),
    ...(games ? { GAMESFOLDER: { parent: "INSTALLFOLDER", name: "games" }, ...games.directories } : {}),
  },
  features: {
    Main: { title: app.name, description: loc("Description"), allowAbsent: false },
  },
  components: bundle
    ? bundle.components
    : {
        Launcher: {
          directory: "INSTALLFOLDER",
          feature: "Main",
          file: { source: `../build/staging/windows/${app.exe}.exe`, id: "LauncherExe" },
        },
        Licenses: {
          directory: "INSTALLFOLDER",
          feature: "Main",
          file: { source: "../build/staging/THIRD_PARTY_LICENSES.txt", id: "LicensesTxt" },
        },
        StartMenu: shortcut("ProgramMenuFolder"),
        Desktop: shortcut("DesktopFolder"),
        ...(games ? games.components : {}),
      },
  ui: {
    dialogs: "folder",
    launch: { file: "LauncherExe", text: loc("Launch") },
  },
  macos: {
    pkg: {
      identifier: app.identifier,
      hostArchitectures: ["arm64", "x86_64"],
      minimumSystemVersion: "13.0",
      cultures: ["en-US", "ja-JP"],
      conclusion: loc("Conclusion"),
    },
    dmg: { volumeName: app.name },
  },
});
