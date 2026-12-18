{
  description = "A keyboard-driven macOS application launcher";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-26.05-darwin";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "aarch64-darwin"
        "x86_64-darwin"
      ];
    in
    {
      packages = nixpkgs.lib.genAttrs systems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.buildGoModule {
            pname = "quicklaunch";
            version = "0.1.0";
            src = self;
            vendorHash = "sha256-1IA05nNoorjul86eaux9CwkNxOkkiact7Cpr9FTee8Y=";
            buildInputs = [ pkgs.libffi ];
            ldflags = [
              "-s"
              "-w"
            ];
            postInstall = ''
              install -Dm644 LICENSE "$out/share/licenses/quicklaunch/LICENSE"
              install -Dm644 vendor/github.com/progrium/darwinkit/LICENSE "$out/share/licenses/quicklaunch/DarwinKit"
            '';
            meta = {
              description = "A keyboard-driven macOS application launcher";
              homepage = "https://github.com/maxRN/quicklaunch";
              license = pkgs.lib.licenses.mit;
              mainProgram = "quicklaunch";
              platforms = systems;
            };
          };
        }
      );

      darwinModules.default =
        {
          config,
          lib,
          pkgs,
          ...
        }:
        let
          cfg = config.services.quicklaunch;
        in
        {
          options.services.quicklaunch = {
            enable = lib.mkEnableOption "Quicklaunch at login";
            package = lib.mkOption {
              type = lib.types.package;
              default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
            };
          };

          config = lib.mkIf cfg.enable {
            environment.systemPackages = [ cfg.package ];
            launchd.user.agents.quicklaunch.serviceConfig = {
              ProgramArguments = [
                (lib.getExe cfg.package)
                "--background"
              ];
              RunAtLoad = true;
            };
          };
        };
    };
}
