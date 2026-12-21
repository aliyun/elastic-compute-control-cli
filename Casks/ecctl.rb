cask "ecctl" do
  version "0.4.0"
  on_macos do
    on_arm do
      sha256 "588a170b10f75594f84bfad5b9413649343f7119af0624d6f471ae678ff85373"
      url "https://ros-public-tools.oss-cn-beijing.aliyuncs.com/github-releases/aliyun/elastic-compute-control-cli/#{version}/ecctl_#{version}_darwin_arm64.tar.gz"
    end
    on_intel do
      sha256 "10a1b11fac70670c8b15e08370a08a35c33ff791121b421afe77ebe56f8d64c8"
      url "https://ros-public-tools.oss-cn-beijing.aliyuncs.com/github-releases/aliyun/elastic-compute-control-cli/#{version}/ecctl_#{version}_darwin_amd64.tar.gz"
    end
  end
  name "ecctl"
  desc "Agent-first command-line controller for Alibaba Cloud elastic computing resources"
  homepage "https://github.com/aliyun/elastic-compute-control-cli"
  livecheck do
    skip "Auto-generated on release."
  end
  depends_on :macos
  binary "ecctl"
  postflight_steps do
    on_macos do
      run "/usr/bin/xattr", args: ["-dr", "com.apple.quarantine", "{{staged_path}}/ecctl"]
    end
  end
end
