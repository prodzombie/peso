{ pkgs }:

pkgs.buildGoModule {
  pname = "peso";
  version = "0.1.0";
  src = pkgs.lib.cleanSource ../.;

  vendorHash = "sha256-tKeMpH92x+8xDyeRFqzjbF4oHr16q5D0X+9Onvdw7zA=";

  subPackages = [ "cmd" ];

  # Enable CGO for SQLite support
  env.CGO_ENABLED = "1";

  # Build dependencies for SQLite
  buildInputs = with pkgs; [
    sqlite
    pkg-config
  ];

  # Rename binary and copy assets
  postInstall = ''
    mv $out/bin/cmd $out/bin/peso
    mkdir -p $out/share/peso
    cp -r ${../.}/migrations $out/share/peso/
    cp -r ${../.}/templates $out/share/peso/ || true
    cp -r ${../.}/static $out/share/peso/ || true
  '';

  meta = with pkgs.lib; {
    description = "A weight tracking application built with Go";
    homepage = "https://github.com/emiliopalmerini/peso";
    license = licenses.mit;
    maintainers = [ ];
  };
}
