package app

import (
	"fmt"
	"strings"
)

// GitHub publishes this Ed25519 key at docs.github.com/en/authentication/keeping-your-account-and-data-secure/githubs-ssh-key-fingerprints.
const githubHost = "github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

const deploySSH = `ssh -F /dev/null -o HostName=ssh.github.com -p 443 -o HostKeyAlias=github.com -o HostKeyAlgorithms=ssh-ed25519 -o StrictHostKeyChecking=yes -o GlobalKnownHostsFile=/dev/null -o "UserKnownHostsFile=$DEPLOY_HOSTS" -o BatchMode=yes -o IdentityAgent=none -o IdentitiesOnly=yes -o ConnectTimeout=15 -i "$DEPLOY_IDENTITY"`

func (p Project) generateSSH() {
	save(p.file("github_hosts"), githubHost)
	run(p.Dir, nil, false, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "AutoDeploy-"+p.Name, "-f", p.file("deploy_key"))
}

func (p Project) prepareSSH() {
	p.generateSSH()
	fmt.Println("Open https://github.com/" + p.Repo + "/settings/keys/new")
	fmt.Println("Title: AutoDeploy-" + p.Name + ". Leave Allow write access unchecked. Paste this public key:")
	fmt.Println(read(p.file("deploy_key.pub")))
	p.confirmSSH()
}

func (p Project) confirmSSH() {
	if strings.EqualFold(ask("After adding the key press Enter to verify, or C to cancel", ""), "c") {
		panic("cancelled. Remove the unused deploy key in GitHub settings")
	}
}
