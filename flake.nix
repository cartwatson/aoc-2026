{
  description = "go dev shell for AoC 2026";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-26.05";

  outputs = {
    nixpkgs,
    ...
  }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
    in {
      devShells.${system}.default = pkgs.mkShell {
        name = "aoc-2026";
        packages = with pkgs; [
          go
          gopls
          gotools
        ];

        shellHook = ''
          echo "Hey siri, queue 'Merry Christmas to my Baby' by Thurl Bailey"
        '';
      };
    };
}
