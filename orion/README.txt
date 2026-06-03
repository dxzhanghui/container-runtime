# v1.4 vs orion client update
/shared_mnt/orion-release/orion-2.7.0-client-update
/shared_mnt/orion-release/orion-2.7.1-client-update
/shared_mnt/orion-release/orion-2.8.0-client-update
# Execute rollback.sh to rollback to docker origin environment, e.g.: 
bash rollback.sh
# Execute start.sh to install orion docker runtime. Before that, ensure the client path defined by ORION_RUNTIME_CLIENT in start.sh is correct. E.g.: 
bash start.sh
