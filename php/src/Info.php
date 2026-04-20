<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.wan2-5.app';

    public static function getInfo(): array
    {
        return [
            'name' => 'wan2_5_app',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Metadata package for https://www.wan2-5.app.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
