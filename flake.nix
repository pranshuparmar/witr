{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";
  };
  outputs =
    {
      self,
      nixpkgs,
    }:
    let
      inherit (nixpkgs) lib;
    in
    {
      packages = lib.genAttrs [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ] (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          # The release this tree is on and its commit, such as 0.4.0-git-4d80410
          # (witr prints it with a v, as the release builds do).
          release = lib.trim (builtins.readFile ./VERSION);
          version =
            if self ? rev then
              "${release}-git-${builtins.substring 0 7 self.rev}"
            else
              "${release}-dirty";
          commit = self.rev or "dirty";
          buildDate = pkgs.lib.concatStringsSep "-" [
            (builtins.substring 0 4 self.lastModifiedDate)
            (builtins.substring 4 2 self.lastModifiedDate)
            (builtins.substring 6 2 self.lastModifiedDate)
          ];
        in
        {
          default = pkgs.buildGoModule {
            pname = "witr";
            inherit version;
            src = lib.cleanSourceWith {
              src = ./.;
              filter =
                path: _:
                let
                  pathRelative = lib.removePrefix (toString ./.) (toString path);
                in
                builtins.any (p: lib.hasPrefix p pathRelative) [
                  "/go.mod"
                  "/internal"
                  "/pkg"
                  "/cmd"
                  "/docs"
                  "/vendor"
                ];
            };

            vendorHash = null;
            # Static, as the release binaries are built.
            env.CGO_ENABLED = 0;
            # Build tools, not something to install: the generators of the man
            # page, the JSON schemas, the playground's fixtures and the README's
            # pictures (the last two are built only with a tag of their own).
            excludedPackages = [
              "internal/tools/docgen"
              "internal/tools/schemagen"
              "docs/fixtures/gen"
              "docs/scripts/readme-images"
            ];
            ldflags = [
              "-X github.com/pranshuparmar/witr/internal/version.Version=v${version}"
              "-X github.com/pranshuparmar/witr/internal/version.Commit=${commit}"
              "-X github.com/pranshuparmar/witr/internal/version.BuildDate=${buildDate}"
            ];

            nativeBuildInputs = [ pkgs.installShellFiles ];
            postInstall = ''
              installManPage ./docs/cli/*.1
            ''
            # Completions come from running the built binary, which a cross build can't do.
            + lib.optionalString (pkgs.stdenv.buildPlatform.canExecute pkgs.stdenv.hostPlatform) ''
              installShellCompletion --cmd witr \
                --bash <($out/bin/witr completion bash) \
                --fish <($out/bin/witr completion fish) \
                --zsh <($out/bin/witr completion zsh)
            '';

            meta = {
              description = "Why is this running?";
              homepage = "https://github.com/pranshuparmar/witr";
              license = lib.licenses.asl20;
            };
          };
        }
      );

      formatter = lib.genAttrs [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ] (
        system: nixpkgs.legacyPackages.${system}.nixfmt-tree
      );

      apps = lib.genAttrs [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ] (system: {
        default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/witr";
        };
      });
    };
}
