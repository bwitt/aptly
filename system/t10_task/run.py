from lib import BaseTest


class RunTask1Test(BaseTest):
    """
    task run: simple commands, 1-word command
    """
    gold_processor = BaseTest.expand_environ

    runCmd = "aptly task run repo list, repo create local, repo drop local, version"


class RunTask2Test(BaseTest):
    """
    task run: commands with args
    """
    runCmd = "aptly task run -- repo list -raw, repo create local, repo list"


class RunTask3Test(BaseTest):
    """
    task run: failure
    """
    expectedCode = 1
    runCmd = "aptly task run -- repo show a, repo create local, repo list"


class RunTask4Test(BaseTest):
    """
    task run: from file
    """
    runCmd = "aptly task run -filename=${testfiles}/task"


class RunTask5Test(BaseTest):
    """
    task run: from file not found
    """
    expectedCode = 1
    runCmd = "aptly task run -filename=not_found"


class RunTask6Test(BaseTest):
    """
    task run: global flags of commands override the ones of task run
    """
    fixtureDB = True
    fixtureCmds = ["aptly snapshot create snap1 from mirror wheezy-main"]
    runCmd = "aptly -architectures=amd64 task run -- snapshot verify -architectures=i386 snap1, snapshot verify snap1"
