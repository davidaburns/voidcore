SELECT
    bi.build,
    majorversion,
    minorversion,
    bugfixversion,
    hotfixversion,
    platform,
    executablehash
FROM build_info bi
INNER JOIN build_executable_hash beh ON beh.build = bi.build
ORDER BY build ASC
