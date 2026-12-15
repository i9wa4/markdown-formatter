{
  description = "markdown-formatter - Markdown heading and table formatter";

  nixConfig = {
    extra-substituters = [
      "https://nix-community.cachix.org"
      "https://cache.numtide.com"
    ];
    extra-trusted-public-keys = [
      "nix-community.cachix.org-1:mB9FSh9qf2dCimDSUo8Zy7bkq5CX+/rkCWyvRCYg3Fs="
      "niks3.numtide.com-1:DTx8wZduET09hRmMtKdQDxNNthLQETkc/yaX7M4qK0g="
    ];
  };

  inputs = {
    # Nixpkgs 26.05 is the last release supporting x86_64-darwin.
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-26.05-darwin";
    flake-parts.url = "github:hercules-ci/flake-parts";
    git-hooks = {
      url = "github:cachix/git-hooks.nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      self,
      flake-parts,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "aarch64-darwin"
        "x86_64-darwin"
        "x86_64-linux"
        "aarch64-linux"
      ];

      imports = [
        inputs.git-hooks.flakeModule
        inputs.treefmt-nix.flakeModule
      ];

      perSystem =
        {
          config,
          pkgs,
          self',
          ...
        }:
        let
          ghWorkflowFiles = "^\\.github/workflows/.*\\.(yml|yaml)$";
          goToolchain = pkgs.go_1_27;
          buildGoModuleWithToolchain = pkgs.buildGoModule.override { go = goToolchain; };
          govulncheckWithToolchain = pkgs.govulncheck.override {
            buildGoLatestModule = buildGoModuleWithToolchain;
          };
          commonDevPackages = with pkgs; [
            gh
            goToolchain
          ];
          goDevPackages = with pkgs; [
            gopls
            golangci-lint
            go-tools
          ];
          ciPackages = with pkgs; [
            gitleaks
            golangci-lint
            govulncheckWithToolchain
          ];
          cdPackages = with pkgs; [
            goreleaser
          ];
          version =
            if (builtins.hasAttr "ref" self && builtins.match "v[0-9]+\\.[0-9]+\\.[0-9]+" self.ref != null) then
              self.ref
            else if (builtins.hasAttr "shortRev" self) then
              "git-${self.shortRev}"
            else
              "dev";
          commit = if (builtins.hasAttr "rev" self) then builtins.substring 0 7 self.rev else "unknown";
          markdownFormatter = "${self'.packages.default}/bin/mdfmt";
          prebuiltRelease = builtins.fromJSON (builtins.readFile ./nix/prebuilt-release.json);
          prebuiltAsset = prebuiltRelease.assets.${pkgs.stdenv.hostPlatform.system};
          rumdlConfig = pkgs.writeText "rumdl.toml" ''
            disable = ["MD041"]

            [MD013]
            code-blocks = false
            headings = false
            reflow = true
          '';
          zizmorConfig = pkgs.writeText "zizmor.yml" ''
            rules:
              cache-poisoning:
                ignore:
                  - release.yml
          '';
        in
        {
          apps = {
            update = {
              type = "app";
              program = "${pkgs.writeShellScriptBin "update" ''
                set -euo pipefail
                exec ${pkgs.nix}/bin/nix flake update "$@"
              ''}/bin/update";
              meta.description = "Update flake inputs.";
            };

            check = {
              type = "app";
              program = "${pkgs.writeShellScriptBin "check" ''
                set -euo pipefail
                exec ${pkgs.nix}/bin/nix flake check --print-build-logs "$@"
              ''}/bin/check";
              meta.description = "Run the flake checks.";
            };
          };

          # nix build
          packages.default = buildGoModuleWithToolchain {
            pname = "markdown-formatter";
            inherit version;
            src = ./.;
            vendorHash = null;
            subPackages = [
              "."
              "cmd/mdfmt"
            ];
            ldflags = [
              "-s"
              "-w"
              "-X github.com/i9wa4/markdown-formatter/internal/version.Version=${version}"
              "-X github.com/i9wa4/markdown-formatter/internal/version.Commit=${commit}"
            ];
          };

          packages.prebuilt = pkgs.stdenvNoCC.mkDerivation {
            pname = "markdown-formatter-prebuilt";
            inherit (prebuiltRelease) version;
            src = pkgs.fetchurl {
              url = "https://github.com/i9wa4/markdown-formatter/releases/download/v${prebuiltRelease.version}/${prebuiltAsset.filename}";
              inherit (prebuiltAsset) sha256;
            };
            unpackPhase = ''
              runHook preUnpack
              mkdir source
              cd source
              tar -xzf "$src"
              runHook postUnpack
            '';
            dontConfigure = true;
            dontBuild = true;
            installPhase = ''
              runHook preInstall
              install -Dm755 markdown-formatter "$out/bin/markdown-formatter"
              ln -s markdown-formatter "$out/bin/mdfmt"
              runHook postInstall
            '';
          };

          checks.build = self'.packages.default;

          # nix develop
          devShells = {
            default = pkgs.mkShell {
              GOTOOLCHAIN = "local";
              buildInputs = commonDevPackages ++ goDevPackages;
              shellHook = ''
                ${config.pre-commit.installationScript}
              '';
            };
            ci = pkgs.mkShell {
              GOTOOLCHAIN = "local";
              buildInputs = commonDevPackages ++ ciPackages;
            };
            cd = pkgs.mkShell {
              GOTOOLCHAIN = "local";
              buildInputs = commonDevPackages ++ cdPackages;
            };
          };

          # nix fmt
          treefmt = {
            projectRootFile = "flake.nix";
            programs = {
              # Nix
              nixfmt.enable = true;
              # Shell
              shfmt = {
                enable = true;
                indent_size = 2;
              };
              # Go
              gofumpt.enable = true;
            };
            settings = {
              formatter = {
                # Markdown
                rumdl = {
                  command = "${pkgs.rumdl}/bin/rumdl";
                  options = [
                    "fmt"
                    "--config"
                    "${rumdlConfig}"
                  ];
                  includes = [ "*.md" ];
                };
                # JSON
                jq = {
                  command = "${pkgs.jq}/bin/jq";
                  options = [ "." ];
                  includes = [ "*.json" ];
                };
              };
              global.excludes = [
                ".direnv"
                ".git"
                "*.lock"
              ];
            };
          };

          # nix flake check (pre-commit hooks)
          pre-commit = {
            check.enable = true;
            settings.hooks = {
              # === General file checks ===
              end-of-file-fixer.enable = true;
              trim-trailing-whitespace.enable = true;
              check-added-large-files.enable = true;
              detect-private-keys.enable = true;
              check-merge-conflicts.enable = true;
              check-json.enable = true;
              check-yaml.enable = true;

              # === Secrets detection ===
              gitleaks = {
                enable = true;
                entry = "${pkgs.gitleaks}/bin/gitleaks git --verbose --redact --staged";
                args = pkgs.lib.mkForce [ ];
                pass_filenames = false;
              };

              # === GitHub Actions linters ===
              actionlint.enable = true;

              ghalint = {
                enable = true;
                entry = "${pkgs.ghalint}/bin/ghalint run";
                files = ghWorkflowFiles;
              };
              pinact = {
                enable = true;
                entry = "${pkgs.pinact}/bin/pinact run";
                files = ghWorkflowFiles;
              };
              zizmor = {
                enable = true;
                entry = "${pkgs.zizmor}/bin/zizmor --config ${zizmorConfig}";
                files = ghWorkflowFiles;
              };

              # === Nix linter ===
              statix = {
                enable = true;
                entry = "${pkgs.bash}/bin/bash -c '${pkgs.statix}/bin/statix check flake.nix'";
                pass_filenames = false;
              };
              deadnix.enable = true;

              # === Markdown linter ===
              rumdl-check = {
                enable = true;
                entry = "${pkgs.rumdl}/bin/rumdl check --config ${rumdlConfig}";
                types = [ "markdown" ];
              };
              mdfmt-format = {
                enable = true;
                name = "mdfmt format";
                entry = "${markdownFormatter} --write";
                types = [ "markdown" ];
              };

              # === Shell ===
              shellcheck.enable = true;

              # === Unified formatter ===
              # Skip in sandbox (treefmt-nix already runs treefmt-check separately)
              treefmt = {
                enable = true;
                entry = "${pkgs.bash}/bin/bash -c 'test -n \"$NIX_BUILD_TOP\" || ${pkgs.nix}/bin/nix fmt'";
                pass_filenames = false;
                always_run = true;
              };

              # === Language-specific linters ===
              # Go
              govet = {
                enable = true;
                entry = "${pkgs.bash}/bin/bash -c 'test -n \"$NIX_BUILD_TOP\" || ${goToolchain}/bin/go vet ./...'";
                pass_filenames = false;
                types = [ "go" ];
              };
            };
          };
        };

      flake.overlays.default = final: _prev: {
        markdown-formatter-prebuilt = self.packages.${final.stdenv.hostPlatform.system}.prebuilt;
      };
    };
}
