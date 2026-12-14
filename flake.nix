{
  description = "Mila Desktop — minimalist anime streaming client";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      supportedSystems = [ "x86_64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};

          frontend = pkgs.buildNpmPackage {
            pname = "mila-frontend";
            version = "1.0.0-alpha.1";
            src = ./frontend;
            npmDepsHash = "sha256-lKwHjiyeLomTcvbSRAcDJIeX0SYa3X1gmh7VDghe6RY=";
            installPhase = ''
              runHook preInstall
              mkdir -p $out
              cp -r dist $out/dist
              runHook postInstall
            '';
          };

          mila = pkgs.buildGoModule {
            pname = "mila";
            version = "1.0.0-alpha.1";
            src = pkgs.lib.cleanSourceWith {
              src = ./.;
              filter = path: type:
                let base = baseNameOf (toString path); in
                !(base == "node_modules" || base == "dist" || base == "bin" || base == ".git");
            };

            vendorHash = "sha256-038mWQY1Afa/5K/cYc3m/hl1eHfQWAnLQ1oECyTyMqU=";
            subPackages = [ "." ];
            doCheck = false;
            tags = [ "desktop" "production" "webkit2_41" ];
            ldflags = [
              "-s"
              "-w"
              "-X mila/internal/version.Version=v1.0.0-alpha.1"
            ];

            nativeBuildInputs = with pkgs; [
              pkg-config
              wrapGAppsHook3
            ];

            buildInputs = with pkgs; [
              gtk3
              webkitgtk_4_1
              glib-networking
            ];

            preBuild = ''
              rm -rf frontend/dist
              cp -r ${frontend}/dist frontend/dist
            '';

            postInstall = ''
              mv $out/bin/mila $out/bin/Mila
              ln -sf Mila $out/bin/mila
              install -Dm644 build/linux/mila.desktop $out/share/applications/mila.desktop
              install -Dm644 build/appicon.png $out/share/icons/hicolor/512x512/apps/mila.png
            '';

            meta = with pkgs.lib; {
              description = "Minimalist desktop anime streaming client";
              homepage = "https://github.com/mila-desktop/desktop";
              mainProgram = "Mila";
              platforms = platforms.linux;
            };
          };
        in
        {
          default = mila;
          inherit mila frontend;
        }
      );

      apps = forAllSystems (system: {
        default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/Mila";
        };
      });

      devShells = forAllSystems (system:
        let pkgs = nixpkgs.legacyPackages.${system}; in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go
              nodejs_20
              pkg-config
              gtk3
              webkitgtk_4_1
            ];
          };
        }
      );
    };
}
