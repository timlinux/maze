{
  description = "Maze - A 3D first-person braille maze adventure game";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            gotools
            go-tools
            golangci-lint
            pre-commit
            # Documentation
            python312Packages.mkdocs
            python312Packages.mkdocs-material
          ];

          shellHook = ''
            echo "Maze - 3D First-Person Braille Adventure Game"
            echo "Go version: $(go version)"
            echo ""
            echo "Commands:"
            echo "  nix run           - Build and run the game"
            echo "  nix run .#docs    - Build and serve documentation"
            echo "  nix run .#lint    - Run linter"
            echo "  nix run .#test    - Run tests"
          '';
        };

        packages = {
          default = pkgs.buildGoModule {
            pname = "maze";
            version = "0.1.0";
            src = ./.;
            vendorHash = null;

            meta = with pkgs.lib; {
              description = "A 3D first-person braille maze adventure game";
              homepage = "https://github.com/timlinux/maze";
              license = licenses.mit;
              maintainers = [ ];
            };
          };

          docs = pkgs.writeShellScriptBin "docs" ''
            cd ${./.}/mkdocs
            ${pkgs.python312Packages.mkdocs}/bin/mkdocs serve
          '';

          lint = pkgs.writeShellScriptBin "lint" ''
            cd ${./.}
            ${pkgs.golangci-lint}/bin/golangci-lint run
          '';

          test = pkgs.writeShellScriptBin "test" ''
            cd ${./.}
            ${pkgs.go}/bin/go test ./...
          '';
        };

        apps = {
          default = {
            type = "app";
            program = "${self.packages.${system}.default}/bin/maze";
          };

          docs = {
            type = "app";
            program = "${self.packages.${system}.docs}/bin/docs";
          };

          lint = {
            type = "app";
            program = "${self.packages.${system}.lint}/bin/lint";
          };

          test = {
            type = "app";
            program = "${self.packages.${system}.test}/bin/test";
          };
        };
      });
}
