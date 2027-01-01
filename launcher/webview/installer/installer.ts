import { defineProduct, importDirectory, loc, shortcutComponent } from "kompou";
import app from "../app.json";

// The definition of the installers of the launcher that plays the games in a WebView. It's only for Windows.
// The name and the version are in app.json, and the texts on the screen are in strings/.
// Start it with arcade pack --webview: cmd/build first puts the launcher and its folder web into build/staging/.

const staging = "../../build/staging";

// The page, and the games as WebAssembly. The launcher looks for them in the folder web next to it.
const web = importDirectory(`${staging}/windows/web`, { directory: "WEBFOLDER", feature: "Main", prefix: "Web" });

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
  icons: { "game.ico": `${staging}/icon.ico` },
  arp: { icon: "game.ico", comments: loc("Description") },
  directories: {
    INSTALLFOLDER: { parent: "ProgramFiles64Folder", name: app.name },
    WEBFOLDER: { parent: "INSTALLFOLDER", name: "web" },
    ...web.directories,
  },
  features: {
    Main: { title: app.name, description: loc("Description"), allowAbsent: false },
  },
  components: {
    Launcher: {
      directory: "INSTALLFOLDER",
      feature: "Main",
      file: { source: `${staging}/windows/${app.exe}.exe`, id: "LauncherExe" },
    },
    Licenses: {
      directory: "INSTALLFOLDER",
      feature: "Main",
      file: { source: `${staging}/THIRD_PARTY_LICENSES.txt`, id: "LicensesTxt" },
    },
    StartMenu: shortcut("ProgramMenuFolder"),
    Desktop: shortcut("DesktopFolder"),
    ...web.components,
  },
  ui: {
    dialogs: "folder",
    launch: { file: "LauncherExe", text: loc("Launch") },
  },
});
