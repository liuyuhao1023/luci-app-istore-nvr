import paramiko
import os

import sys
ROUTER_IP = os.environ.get('ROUTER_IP') or (sys.argv[1] if len(sys.argv) > 1 else '192.168.1.34')
PORT = 22
USER = 'root'
PASS = 'Abc18928712837'

BASE_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
LOCAL_BINARY = os.path.join(BASE_DIR, 'backend', 'istore-nvr')
LOCAL_DIST = os.path.join(BASE_DIR, 'backend', 'dist')

def deploy():
    print('Connecting to router', ROUTER_IP, '...')
    ssh = paramiko.SSHClient()
    ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    ssh.connect(ROUTER_IP, port=PORT, username=USER, password=PASS)

    print('Stopping nvr-manager service...')
    stdin, stdout, stderr = ssh.exec_command('/etc/init.d/nvr-manager stop; killall -9 nvr-manager 2>/dev/null')
    stdout.read()

    sftp = ssh.open_sftp()

    print(f'Uploading istore-nvr binary from {LOCAL_BINARY} to /tmp/nvr-manager...')
    sftp.put(LOCAL_BINARY, '/tmp/nvr-manager')

    print(f'Uploading frontend dist from {LOCAL_DIST} to /usr/share/nvr-manager/dist...')
    remote_base = '/usr/share/nvr-manager/dist'

    for root, dirs, files in os.walk(LOCAL_DIST):
        rel_dir = os.path.relpath(root, LOCAL_DIST).replace('\\', '/')
        remote_sub = remote_base if rel_dir == '.' else remote_base + '/' + rel_dir
        try:
            sftp.mkdir(remote_sub)
        except Exception:
            pass
        for f in files:
            local_file = os.path.join(root, f)
            remote_file = remote_sub + '/' + f
            sftp.put(local_file, remote_file)
            print('Uploaded', f)

    sftp.close()

    print('Moving binary to /usr/bin/nvr-manager and restarting...')
    commands = [
        'mv /tmp/nvr-manager /usr/bin/nvr-manager',
        'chmod 755 /usr/bin/nvr-manager',
        '/etc/init.d/nvr-manager restart'
    ]
    stdin, stdout, stderr = ssh.exec_command(' && '.join(commands))
    print('Output:', stdout.read().decode())
    print('Error:', stderr.read().decode())

    ssh.close()
    print('Deployment completed!')

if __name__ == '__main__':
    deploy()
