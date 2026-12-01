## 0.7.3 (2026-12-01)

FEATURES:

- Add `proxmox_storage_contents` data source to list volume content of a storage on a node (`/nodes/{node}/storage/{storage}/content`) with optional `content` filtering and deterministic `volid` ordering.

FIXES:

- Treat rotated-out retained `proxmox_nocloud_iso` task UPIDs (HTTP 400 `upid: no such task` or 404) as finished and fall back to the authoritative storage volume existence check during refresh and destroy, while keeping other HTTP 400 task errors fail-closed.

## 0.7.2 (2026-11-24)

FIXES:

- Continue QEMU VMID allocation when Proxmox reports that the candidate guest ID is already in use.

## 0.7.1 (2026-10-16)

FIXES:

- `proxmox_qemu_vm` no longer adopts or deletes an unrelated guest that reused a tracked VMID. Proxmox hands a freed VMID to the next guest, so a guest that disappeared out of band could be replaced at the same node/VMID, and refresh and destroy then targeted the new guest. The recorded `name` is now checked: a guest at the tracked VMID under a different name means the tracked guest is gone, so refresh removes it from state, destroy neither stops nor deletes the other guest, and update fails. Create and clone persist the name as soon as the API accepts the guest, and a rename whose reply is lost keeps both names valid until a refresh observes the result.

NOTES:

- Renaming a guest outside Terraform now makes Terraform treat it as deleted and leaves the renamed guest unmanaged. Rename guests through Terraform, or re-import them. Guests without a recorded name (imported or unnamed) are not checked until a refresh records one.

## 0.7.0 (2026-10-09)

FEATURES:

- Safely update a marked NoCloud seed ISO in place on a stopped VM. Private attachment history binds the managed volume to node, VMID and slot; live config digest protects the PUT, and readback verifies the new attachment. Authorized pending intent survives ambiguous PUT outcomes; refresh only confirms the exact previously-authorized target if Terraform skips Update during recovery. Refresh never adopts foreign media.
- Add `nocloud_seed_update_from` as an explicit exact-volume migration authorization for older/imported VMs without private attachment history. Hard disks, running guests, missing digests and second seeds remain rejected.

FIXES:

- Fix the disk resize validation type assertion and test formatting lint errors introduced in v0.6.0.

NOTES:

- Keep cloud-init instance-id stable when reusing a VM. Replacing an ISO does not automatically rerun per-instance initialization or bypass guest datasource caching; run only the required idempotent modules. New seed files must remain generation-unique with create-before-destroy ordering. Real guest/storage acceptance testing remains required.

## 0.6.0 (2026-10-09)

FEATURES:

- Add `proxmox_qemu_vm.disk_resize`, a map of existing disk slots to absolute integer GiB targets. Clone/create and updates resize through the Proxmox asynchronous `/resize` API before starting the guest, preserving the inherited volume. Equal sizes are no-ops; shrinking, missing disks, CD-ROMs and conflicting disk/raw configuration are rejected.

NOTES:

- Resize requires `VM.Config.Disk` and `Datastore.AllocateSpace`. Refresh never resizes; guest partitions and filesystems must be expanded separately (for example with cloud-init growpart/resizefs). Real storage and guest expansion still require environment acceptance testing.

## 0.5.1 (2026-09-13)

FIXES:

- Retry `proxmox_qemu_vm` create and clone when an auto-allocated `vm_id` is claimed concurrently: Proxmox rejects the POST with `config file already exists`, and the provider now allocates a fresh ID through `/cluster/nextid` (honoring `vm_id_start`) and resubmits, up to 5 retries. Explicit `vm_id` conflicts still fail immediately.

## 0.5.0 (2026-09-09)

FEATURES:

- Add declarative `power` to `proxmox_qemu_vm` and `proxmox_lxc_container`: applies reconcile stopped guests to running and running guests to stopped, while refresh stays side-effect free and only mirrors observed drift.
- `power = false` shuts guests down gracefully with `power_shutdown_timeout` seconds (default 60, range 1–600) before Proxmox force-stops them server-side, and config PUTs are sent while the guest is stopped.

FIXES:

- Track LXC containers in state before the power-on start task, so a failed start leaves the container retryable instead of orphaned.

NOTES:

- `power` is mutually exclusive with `start_on_create` on QEMU; `stop_on_destroy` behavior is unchanged, and paused QEMU guests count as powered on. Applies overwrite out-of-band power operations — unset `power` to stop managing it. Actual guest shutdown timing was verified against API mocks only; see the [real-environment acceptance checklist](https://github.com/Indexyz/terraform-provider-proxmox/blob/v0.5.0/docs/guides/nocloud-runner-vm.md#real-environment-acceptance-checklist).

## 0.4.0 (2026-09-09)

FEATURES:

- Add `proxmox_nocloud_iso` to generate a `CIDATA` ISO containing generic `user-data`, `meta-data`, and `network-config`, upload it with API-token authentication, and manage its exact storage volume through retryable cleanup.
- Add QEMU `start_on_create` and `stop_on_destroy` lifecycle hooks: start only after clone and configuration finish, and await stop before deletion. Refresh and ordinary updates never restart a stopped guest.
- Add `nocloud_cdrom_slot` to opt into seed attachment safety, including exact ISO visibility on the VM node, same-slot replacement of the VM's Proxmox-generated cloud-init drive, and rejection of disk overwrites or multiple seeds. Include a generation-based provisioning guide with VM replacement and ordered ISO cleanup.

FIXES:

- Retain accepted create, clone, upload, and ISO deletion tasks across interrupted waits; reconcile tasks on their actual owner node and reject invalid task acknowledgements or status responses instead of reporting false success.
- Send the correct `target` parameter when cloning QEMU guests across nodes, and preserve stop or delete polling errors so failed operations remain retryable.
- Preserve configured QEMU disk-map keys, including an explicitly empty map, when cloning templates with inherited disks. Send only changed disk and network slots during updates, avoiding unintended writes of inherited attachments and Terraform Core state inconsistencies.

NOTES:

- `stop_on_destroy` performs a hard power-off, not a graceful guest shutdown. Marked seed changes to a different ISO require VM replacement; the guide uses `replace_triggered_by` to preserve dependency ordering.
- Sensitive cloud-init content remains plaintext in Terraform state, the uploaded ISO, and private temporary staging files. Protect these locations and sanitize logs. Guest DHCP, cloud-init activation, Runner operation, and multi-node behavior still require the [real-environment acceptance checklist](https://github.com/Indexyz/terraform-provider-proxmox/blob/v0.4.0/docs/guides/nocloud-runner-vm.md#real-environment-acceptance-checklist).

## 0.3.0 (2026-09-08)

FEATURES:

- Add the `proxmox_qemu_vms` data source to search QEMU guests and templates cluster-wide by exact `name`, `node`, and `template` flag, with numerically sorted results ready for `clone.source_vmid`.
- Extend the `proxmox_storages` data source with `type` and `largest` filters and a computed `capacity_bytes` per storage, aggregating the highest reported capacity across cluster nodes.

FIXES:

- Decode the numeric `template` and `shared` flags returned by `/cluster/resources` as booleans; plain `*bool` decoding failed on any response containing guest or storage entries.

## 0.2.0 (2026-09-06)

FEATURES:

- Add automatic QEMU VMID allocation through `/cluster/nextid` when `vm_id` is omitted, with an optional `vm_id_start` allocation floor and early identity persistence after successful create or clone tasks.

FIXES:

- Wait for QEMU create, clone, and delete tasks to finish before returning, and correctly parse imported guest firewall VMIDs.
- Align PVE 9 user-group, role-privilege, pool-member, and pool/group deletion handling with the live API.
- Treat PVE 9's exact HTTP 500 response for a missing QEMU config as not found while retaining the underlying API error context.

## 0.1.0 (2026-07-20)

BREAKING CHANGES:

- `proxmox_qemu_vm.raw.extra_config` no longer accepts `scsihw`, `tablet`, `numa`, `vcpus`, `cpuunits`, `cpulimit`, `balloon`, `shares`, or `hugepages`. Move those values to their typed top-level attributes.

FEATURES:

- Add first-class LXC container management, including clone workflows, typed network and mount-point blocks, and LXC snapshots.
- Add QEMU snapshots and typed QEMU SCSI controller, tablet, VGA, serial, CPU, NUMA, and memory-balloon configuration.
- Add storage pool management and inventory, plus URL-based storage file downloads.
- Add role, user, ACL, and API token management with matching user and role data sources.
- Add cluster, node, and guest firewall options; cluster firewall aliases, IP sets, security groups, and scoped firewall rules.
- Add backup jobs, replication jobs, cluster metrics servers, and Proxmox VE 9 HA resource enrollment.
- Add Proxmox VE 9 LDAP, Active Directory, and OpenID Connect realm management with write-only secret rotation, plus public realm lookup.
- Add provider configuration and troubleshooting guidance, and upgrade the acceptance smoke environment to Proxmox VE 9.2.

FIXES:

- Resolve CI lint failures and synchronize generated provider reference documentation.
