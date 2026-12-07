"""Persistent volume identity/archive controls, independent of crypto qualification."""
import copy
import io
import json
from pathlib import Path
import tarfile
import tempfile
import subprocess
import unittest
from unittest.mock import patch
import execution_storage as storage
import full_network as network
import test_prover_service as prover_controls
import test_cold_snapshot as snapshot_controls
import cold_snapshot

class ExecutionStorageControls(unittest.TestCase):
    def manifest(self, root):
        value=prover_controls.IndependentProverTests().manifest(root)
        value['execution_storage']='docker-volume'
        return value

    def archive(self, path, fault=None):
        with tarfile.open(path,'w') as out:
            for name,body in [('chaindata/LOCK',b''),('chaindata/wal-v2',b'committed journal'),
                              ('chaindata/data-v2/ab/1234',b'complete materialized value')]:
                entry=tarfile.TarInfo(name);entry.size=len(body);out.addfile(entry,io.BytesIO(body))
            link=tarfile.TarInfo('chaindata/wal');link.type=tarfile.SYMTYPE;link.linkname='data-v2'
            if fault=='alias':link.linkname='/outside'
            if fault!='missing':out.addfile(link)
            if fault in ('path','duplicate','hardlink','device'):
                name={'path':'../outside','duplicate':'chaindata/LOCK','hardlink':'alias','device':'device'}[fault]
                entry=tarfile.TarInfo(name)
                if fault=='hardlink':entry.type=tarfile.LNKTYPE;entry.linkname='chaindata/LOCK'
                if fault=='device':entry.type=tarfile.CHRTYPE
                out.addfile(entry)

    def test_compose_native_mounts_are_separate_owned_and_preserve_legacy_bind(self):
        root=Path('/private/fixture');value=self.manifest(root)
        spec=network.specification(root,value)
        self.assertEqual(len(spec['volumes']),3)
        for i in (1,2,3):
            role=f'el-{i}'
            self.assertEqual(spec['services'][role]['volumes'][0],role+'-data:/data')
            entry=spec['volumes'][role+'-data']
            self.assertEqual(entry['labels']['org.eth2030.role'],role)
            self.assertEqual(entry['name'],value['project']+'-'+role+'-data')
        del value['execution_storage']
        legacy=network.specification(root,value)
        self.assertNotIn('volumes',legacy)
        self.assertEqual(legacy['services']['el-1']['volumes'][0],str(root)+'/el-1:/data')
        value['execution_storage']='unknown'
        with self.assertRaises(ValueError):network.specification(root,value)

    def test_native_volume_preflight_rejects_missing_wrong_owner_and_host_bind_driver(self):
        value=self.manifest(Path('/fixture'))
        entries=storage.selected(value)
        def docker(*args):
            entry=next(e for e in entries.values() if e['name']==args[2])
            return json.dumps([{'Name':entry['name'],'Driver':'local','Options':None,'Labels':entry['labels'],'CreatedAt':'frozen'}])
        self.assertEqual(len(storage.inspect(value,docker)),3)
        for change in ({'Driver':'nfs'},{'Options':{'device':'/host'}},{'Labels':{}},{'Name':'different'}):
            def wrong(*args):
                info=json.loads(docker(*args))[0];info.update(change);return json.dumps([info])
            with self.subTest(change=change),self.assertRaises(ValueError):storage.inspect(value,wrong)
        def absent(*args):raise RuntimeError('volume missing')
        with self.assertRaises(RuntimeError):storage.inspect(value,absent)
        names=' '.join(e['name'] for e in entries.values())
        with self.assertRaises(ValueError):storage.assert_new(value,lambda *args:names)

    def test_complete_archive_rejects_missing_guard_external_paths_aliases_and_special_files(self):
        with tempfile.TemporaryDirectory() as directory:
            for fault in (None,'missing','alias','path','duplicate','hardlink','device'):
                path=Path(directory)/(str(fault)+'.tar');self.archive(path,fault)
                if fault is None:
                    info=storage.archive_info(path);self.assertEqual(info['guard'],'data-v2');self.assertEqual(info['entries'],4)
                else:
                    with self.subTest(fault=fault),self.assertRaises(ValueError):storage.archive_info(path)

    def test_archive_receipts_require_every_role_and_exact_complete_bytes(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);value=self.manifest(root);folder=root/'execution-volumes-123';folder.mkdir()
            exports={}
            for role,entry in storage.selected(value).items():
                path=folder/(role+'.tar');self.archive(path)
                exports[role]={'volume':entry['name'],'archive':str(path.relative_to(root)),**storage.archive_info(path)}
            self.assertTrue(storage.verify_exports(root,value,exports))
            for fault in ('missing','wrong-owner','wrong-path','wrong-hash'):
                altered=copy.deepcopy(exports)
                if fault=='missing':altered.pop('el-3')
                elif fault=='wrong-owner':altered['el-1']['volume']='different'
                elif fault=='wrong-path':altered['el-1']['archive']='../other.tar'
                else:altered['el-1']['sha256']='0'*64
                with self.subTest(fault=fault),self.assertRaises(ValueError):storage.verify_exports(root,value,altered)
            with (folder/'el-1.tar').open('r+b') as stream:stream.seek(1024);stream.write(b'changed')
            with self.assertRaises((ValueError,tarfile.TarError)):storage.verify_exports(root,value,exports)

    def test_export_rejects_live_or_mismatched_node_mount_before_archive(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);value=self.manifest(root);processes={role:{'id':role} for role in storage.selected(value)}
            for fault in ('live','bind','wrong-name','another-consumer'):
                output=root/fault;output.mkdir()
                def docker(*args):
                    role=args[1] if args[0]=='inspect' else None
                    if role:
                        return json.dumps([{'State':{'Running':fault=='live'},'Mounts':[{'Destination':'/data','Type':'bind' if fault=='bind' else 'volume','Name':'wrong' if fault=='wrong-name' else storage.selected(value)[role]['name']}]}])
                    return 'running-consumer' if fault=='another-consumer' else ''
                with patch.object(storage,'inspect',return_value={}),patch.object(storage.subprocess,'run') as run:
                    with self.subTest(fault=fault),self.assertRaises(ValueError):storage.export(root,output,value,processes,docker)
                    run.assert_not_called()

    def test_actual_restore_shell_preserves_guards_and_never_overwrites_nonempty_targets(self):
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory);archive=root/'complete.tar';self.archive(archive)
            storage.archive_info(archive)
            empty=root/'empty target';empty.mkdir()
            args=['sh','-c',storage.RESTORE_SCRIPT,'restore',str(empty),str(archive)]
            self.assertEqual(subprocess.run(args,capture_output=True).returncode,0)
            self.assertTrue((empty/'chaindata/wal').is_symlink())
            expected=(empty/'chaindata/data-v2/ab/1234').read_bytes()
            self.assertNotEqual(subprocess.run(args,capture_output=True).returncode,0)
            self.assertEqual((empty/'chaindata/data-v2/ab/1234').read_bytes(),expected)
            # An unreadable/missing target is not mistaken for an empty one.
            missing=root/'missing'
            bad=['sh','-c',storage.RESTORE_SCRIPT,'restore',str(missing),str(archive)]
            self.assertNotEqual(subprocess.run(bad,capture_output=True).returncode,0)
            self.assertFalse(missing.exists())

    def test_complete_cold_snapshot_includes_volume_archives_and_rejects_corruption(self):
        with tempfile.TemporaryDirectory() as directory:
            root=snapshot_controls.SnapshotControls().source(Path(directory)/'source')
            value=json.loads((root/'campaign.json').read_text())
            value['execution_storage']='docker-volume'
            (root/'campaign.json').write_text(json.dumps(value))
            output=Path(directory)/'snapshot'
            def export(source,dest,campaign,processes,docker):
                folder=dest/'execution-volumes-123';folder.mkdir()
                records={}
                for role,entry in storage.selected(campaign).items():
                    path=folder/(role+'.tar');self.archive(path)
                    records[role]={'volume':entry['name'],'archive':str(path.relative_to(dest)),**storage.archive_info(path)}
                return records
            with patch.object(cold_snapshot,'stopped_processes',return_value={'fixture':'clean'}),patch.object(storage,'export',side_effect=export):
                self.assertTrue(cold_snapshot.snapshot(root,output)['complete'])
            self.assertTrue(cold_snapshot.verify(output)['complete'])
            receipt=json.loads(cold_snapshot.receipt_path(output).read_text())
            self.assertEqual(set(receipt['execution_volumes']),{'el-1','el-2'})
            archive=output/receipt['execution_volumes']['el-1']['archive']
            archive.write_bytes(b'incomplete export')
            with self.assertRaises(ValueError):cold_snapshot.verify(output)

if __name__=='__main__':unittest.main()
